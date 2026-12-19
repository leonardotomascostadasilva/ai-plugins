#!/usr/bin/env python3
"""Runs the `checks` blocks of a Markdown file (or a whole plain file) and
prints one line when all pass, or each open check with its reason, its log and
a digest of at most 30 lines.

Usage: python3 check.py [--only <id-prefix>] <file>
Exit: 0 all pass, 1 some open, 2 a wrong call or file.

In Markdown, only fenced blocks whose info string starts with the word
"checks" count, and a block closes only on a bare fence of the same character
at least as long as its opener, as in CommonMark, so a checks block quoted
inside another code block stays text. A file without any code block is all
checks. A check is a group of `key: value` lines (id, run, exit, contains,
absent, timeout); a blank line ends it. Each check runs with `sh -c` from the
repository root in its own process group, which a timeout stops.
"""

import os
import re
import signal
import subprocess
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from digest import ANSI, digest  # noqa: E402

NAME = "check.py"
FENCE = re.compile(r"^ {0,3}(`{3,}|~{3,})(.*)$")
ID = re.compile(r"^[a-z0-9][a-z0-9-]*$")
KEYS = "id, run, exit, contains, absent or timeout"


class Wrong(Exception):
    pass


def check_lines(text):
    """The lines that hold checks: those of every checks block, or all of them."""
    body, markdown, opener, in_checks = [], False, "", False
    for line in text.splitlines():
        m = FENCE.match(line)
        marker, info = (m[1], m[2].strip()) if m else ("", "")
        if not opener and marker:
            markdown, opener = True, marker
            in_checks = info.split()[:1] == ["checks"]
            if in_checks:
                body.append("")
        elif opener and marker and not info and marker[0] == opener[0] and len(marker) >= len(opener):
            opener, in_checks = "", False
        elif in_checks:
            body.append(line)
    if opener:
        raise Wrong("a checks block is not closed" if in_checks else "a code block is not closed")
    return body if markdown else text.splitlines()


def parse(text):
    checks, seen, current = [], set(), None

    def finish():
        nonlocal current
        if current is None:
            return
        if not current["id"]:
            raise Wrong(f'a check has no id (run: "{current["run"]}")')
        if not current["run"]:
            raise Wrong(f"check {current['id']} has no run")
        checks.append(current)
        current = None

    for line in check_lines(text):
        line = line.strip()
        if not line:
            finish()
            continue
        if line.startswith("#"):
            continue
        if ":" not in line:
            raise Wrong(f'line "{line}" is not key: value')
        key, value = (part.strip() for part in line.split(":", 1))
        if current is None:
            current = {"id": "", "run": "", "exit": 0, "timeout": 300, "contains": [], "absent": []}
        cid = current["id"]
        if key == "id":
            if not ID.match(value):
                raise Wrong(f'id "{value}": use lowercase letters, digits and hyphens')
            if cid or value in seen:
                raise Wrong(f'id "{value}" is repeated')
            seen.add(value)
            current["id"] = value
        elif key == "run":
            if current["run"]:
                raise Wrong(f"check {cid} has two runs")
            current["run"] = value
        elif key == "exit":
            if not value.isdigit() or int(value) > 255:
                raise Wrong(f'check {cid}: exit "{value}" is not a code from 0 to 255')
            current["exit"] = int(value)
        elif key in ("contains", "absent"):
            if not value:
                raise Wrong(f"check {cid}: {key} needs text")
            current[key].append(value)
        elif key == "timeout":
            if not value.isdigit() or int(value) <= 0:
                raise Wrong(f'check {cid}: timeout "{value}" is not a positive number of seconds')
            current["timeout"] = int(value)
        else:
            raise Wrong(f'check {cid}: unknown key "{key}": use {KEYS}')
    finish()
    if not checks:
        raise Wrong("no checks")
    return checks


def git_path(name):
    proc = subprocess.run(["git", "rev-parse", "--path-format=absolute", "--git-path", name],
                          capture_output=True, text=True)
    return Path(proc.stdout.strip()) if proc.returncode == 0 else None


def run_check(check, root, log):
    """Runs one check; returns its exit code, or None when it timed out."""
    with log.open("wb") as out:
        proc = subprocess.Popen(["sh", "-c", check["run"]], cwd=root, stdin=subprocess.DEVNULL,
                                stdout=out, stderr=subprocess.STDOUT, start_new_session=True)
        try:
            return proc.wait(timeout=check["timeout"])
        except subprocess.TimeoutExpired:
            os.killpg(proc.pid, signal.SIGTERM)
            try:
                proc.wait(timeout=2)
            except subprocess.TimeoutExpired:
                os.killpg(proc.pid, signal.SIGKILL)
                proc.wait()
            return None


def main(argv):
    def fail(message):
        print(f"{NAME}: {message}")
        return 2

    only, file = "", ""
    args = list(argv)
    while args:
        arg = args.pop(0)
        if arg == "--only":
            if not args or not args[0]:
                return fail("--only needs an id prefix")
            only = args.pop(0)
        elif arg.startswith("-"):
            return fail(f"unknown option {arg}")
        elif file:
            return fail("give one checks file")
        else:
            file = arg
    if not file:
        return fail("usage: check.py [--only <id-prefix>] <file>")
    try:
        text = Path(file).read_text(encoding="utf-8", errors="replace").replace("\r", "")
    except OSError:
        return fail(f"{file}: cannot read it")

    proc = subprocess.run(["git", "rev-parse", "--show-toplevel"], capture_output=True, text=True)
    if proc.returncode != 0:
        return fail("run check.py inside a git repository")
    root = proc.stdout.strip()
    try:
        checks = parse(text)
    except Wrong as e:
        return fail(f"{file}: {e}")
    logs = git_path("maestro-checks")
    if logs is None:
        return fail("cannot create the log directory")
    logs.mkdir(parents=True, exist_ok=True)

    chosen = [c for c in checks if c["id"].startswith(only)]
    if not chosen:
        return fail(f'no check id starts with "{only}"')
    opened = []
    for check in chosen:
        log = logs / f"{check['id']}.log"
        got = run_check(check, root, log)
        reasons = []
        if got is None:
            reasons.append(f"timed out after {check['timeout']}s")
        elif got != check["exit"]:
            reasons.append(f"exit {got if got >= 0 else 128 - got}, want {check['exit']}")
        output = ANSI.sub("", log.read_bytes().decode("utf-8", errors="replace"))
        reasons += [f'missing "{s}"' for s in check["contains"] if s not in output]
        reasons += [f'unwanted "{s}"' for s in check["absent"] if s in output]
        if not reasons:
            continue
        opened.append(check["id"])
        print(f"open {check['id']}: {'; '.join(reasons)}\n  run: {check['run']}\n  log: {log}")
        if output:
            shown = digest(output.splitlines(), ok=False)
            for line in shown[:30]:
                print(f"  | {line}")
            if len(shown) > 30:
                print("  | ... (see the log)")

    scope = f' (only "{only}")' if only else ""
    if not opened:
        print(f"{NAME}: {len(chosen)} of {len(chosen)} pass{scope}")
        return 0
    print(f"{NAME}: {len(opened)} of {len(chosen)} open{scope}: {' '.join(opened)}")
    return 1


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
