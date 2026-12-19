#!/usr/bin/env python3
"""Maestro factory: run approved tickets one at a time, each in a fresh
headless session (claude -p --agent maestro:maestro), so no ticket inherits
another's context and nobody has to /clear between them.

Needs Python 3.9 or later on macOS or Linux.

Usage: factory.py [--dry-run] [--timeout MIN] <ticket>... [-- <claude args>]

  <ticket>   a ticket file, a directory of ticket files (taken in name order,
             which tasks numbers in dependency order), or an issue number
             such as 12 or #12. Give them blockers first.
  --dry-run  print the plan and the prompt, run nothing.
  --timeout  minutes one ticket may take (default 60).
  -- ...     arguments for claude in place of the default
             --permission-mode acceptEdits.

A ticket counts as done only when its session ends with
"MAESTRO-RESULT: done", it leaves no uncommitted changes, and the factory's
own run of check.py on the ticket's checks block passes. The factory stops at
the first ticket that is not done, because later ones may depend on it. Each
result goes to a ledger in the git directory; rerunning the same command skips
the tickets already done. Exit: 0 all done, 1 a ticket blocked or failed,
2 a usage or setup error.
"""

import argparse
import csv
import json
import os
import re
import shutil
import signal
import subprocess
import sys
import time
from datetime import datetime
from pathlib import Path

CHECK_PY = Path(__file__).resolve().parents[2] / "verify" / "scripts" / "check.py"
DEFAULT_CLAUDE_ARGS = ["--permission-mode", "acceptEdits"]
LEDGER_FIELDS = ["ticket", "status", "time", "cost_usd", "session", "log", "reason"]

RESULT = re.compile(r"^[\s*`>]*MAESTRO-RESULT:\s*(done|blocked|failed)\b[\s:—-]*(.*?)[\s*`]*$", re.M)
CHECKS_FENCE = re.compile(r"^ {0,3}(`{3,}|~{3,})[ \t]*checks\b", re.M)
ISSUE = re.compile(r"^#?(\d+)$")

PROMPT = """Factory window. Ticket: {ticket}

The ticket is approved and you are authorized to implement it on the current branch ({branch}). Run implement, verify and review for this ticket only, following your skills; fix what verify or review finds and commit the fixes. Do not open a pull request. Criteria marked (manual) are for a person: list them under Open in the handoff; they do not block.

Write the handoff, then end your reply with exactly one last line:
MAESTRO-RESULT: done
or MAESTRO-RESULT: blocked <what the user must decide>
or MAESTRO-RESULT: failed <what went wrong>
"""


class SetupError(Exception):
    pass


def git(*args, cwd=None):
    proc = subprocess.run(["git", *args], cwd=cwd, capture_output=True, text=True)
    if proc.returncode != 0:
        raise SetupError(proc.stderr.strip() or f"git {' '.join(args)} failed")
    return proc.stdout.strip()


def dirty(root):
    return git("status", "--porcelain", "--untracked-files=no", cwd=root) != ""


def check_repository():
    try:
        root = Path(git("rev-parse", "--show-toplevel"))
    except SetupError:
        raise SetupError("not inside a git repository")
    try:
        branch = git("symbolic-ref", "--quiet", "--short", "HEAD", cwd=root)
    except SetupError:
        raise SetupError("HEAD is detached; switch to a work branch first")
    try:
        default = git("symbolic-ref", "--quiet", "--short", "refs/remotes/origin/HEAD", cwd=root)
        default = default.removeprefix("origin/")
    except SetupError:
        default = ""
    if branch in {default, "main", "master"}:
        raise SetupError(f"on the default branch ({branch}); switch to a work branch first")
    if dirty(root):
        raise SetupError("tracked changes are not committed; commit or stash them first")
    state = Path(git("rev-parse", "--path-format=absolute", "--git-path", "maestro-factory", cwd=root))
    return root, branch, state


def expand(tickets, root):
    queue = []
    for ticket in tickets:
        path = root / ticket if not Path(ticket).is_absolute() else Path(ticket)
        if path.is_dir():
            files = sorted(p for p in path.iterdir() if p.is_file() and p.suffix == ".md")
            if not files:
                raise SetupError(f"no ticket files in {ticket}")
            queue += [str(p.relative_to(root)) if p.is_relative_to(root) else str(p) for p in files]
        elif path.is_file():
            queue.append(str(path.relative_to(root)) if path.is_relative_to(root) else str(path))
        else:
            queue.append(ticket)
    return queue


class Ledger:
    def __init__(self, path):
        self.path = path

    def done(self):
        if not self.path.exists():
            return set()
        last = {}
        with self.path.open(newline="") as f:
            for row in csv.DictReader(f, delimiter="\t"):
                last[row["ticket"]] = row["status"]
        return {ticket for ticket, status in last.items() if status == "done"}

    def add(self, **row):
        new = not self.path.exists()
        with self.path.open("a", newline="") as f:
            writer = csv.DictWriter(f, LEDGER_FIELDS, delimiter="\t", lineterminator="\n")
            if new:
                writer.writeheader()
            writer.writerow(row)


def run_session(prompt, claude_args, root, log, timeout):
    """Runs one headless session. Returns (status, reason, cost, session)."""
    cmd = ["claude", "-p", prompt, "--agent", "maestro:maestro", "--output-format", "json", *claude_args]
    proc = subprocess.Popen(cmd, cwd=root, stdin=subprocess.DEVNULL, stdout=subprocess.PIPE,
                            stderr=subprocess.PIPE, text=True, start_new_session=True)
    try:
        out, err = proc.communicate(timeout=timeout)
    except subprocess.TimeoutExpired:
        os.killpg(proc.pid, signal.SIGTERM)
        try:
            out, err = proc.communicate(timeout=10)
        except subprocess.TimeoutExpired:
            os.killpg(proc.pid, signal.SIGKILL)
            out, err = proc.communicate()
        log.write_text(out + err)
        return "failed", f"timed out after {timeout}s", None, None

    try:
        data = json.loads(out)
    except json.JSONDecodeError:
        data = {"result": out}
    text = data.get("result") or ""
    log.write_text(text + ("\n--- stderr\n" + err if err else "") + "\n--- json\n" + out)
    cost, session = data.get("total_cost_usd"), data.get("session_id")

    if data.get("is_error"):
        return "failed", f"session error: {data.get('subtype', 'unknown')}", cost, session
    matches = RESULT.findall(text)
    if not matches:
        return "failed", f"no MAESTRO-RESULT line (claude exit {proc.returncode})", cost, session
    status, reason = matches[-1]
    return status, reason.strip(), cost, session


def ticket_text(ticket, root, state):
    """The ticket's body, from its file or from GitHub, or None when it cannot be read."""
    path = Path(ticket) if Path(ticket).is_absolute() else root / ticket
    if path.is_file():
        return path
    issue = ISSUE.match(ticket)
    if not issue or not shutil.which("gh"):
        return None
    proc = subprocess.run(["gh", "api", f"repos/{{owner}}/{{repo}}/issues/{issue[1]}", "--jq", ".body"],
                          cwd=root, capture_output=True, text=True)
    if proc.returncode != 0:
        return None
    saved = state / "tickets" / f"{issue[1]}.md"
    saved.parent.mkdir(parents=True, exist_ok=True)
    saved.write_text(proc.stdout)
    return saved


def gate(ticket, root, state, log):
    """Runs check.py on the ticket. Returns (passed, note)."""
    path = ticket_text(ticket, root, state)
    if path is None:
        return True, "checks not run: ticket body not found"
    if not CHECKS_FENCE.search(path.read_text()):
        return True, "no checks block"
    proc = subprocess.run([sys.executable, str(CHECK_PY), str(path)], cwd=root, capture_output=True, text=True)
    with log.open("a") as f:
        f.write("\n--- check.py\n" + proc.stdout + proc.stderr)
    last = (proc.stdout.strip().splitlines() or ["check.py gave no output"])[-1]
    return proc.returncode == 0, last


def money(cost):
    return f"${cost:.2f}" if isinstance(cost, (int, float)) else "$?"


def main(argv):
    claude_args = DEFAULT_CLAUDE_ARGS
    if "--" in argv:
        split = argv.index("--")
        argv, claude_args = argv[:split], argv[split + 1:]
    parser = argparse.ArgumentParser(prog="factory.py", description="Run approved Maestro tickets one at a time.")
    parser.add_argument("tickets", nargs="+", metavar="ticket")
    parser.add_argument("--dry-run", action="store_true")
    parser.add_argument("--timeout", type=float, default=60, metavar="MIN")
    args = parser.parse_args(argv)

    try:
        root, branch, state = check_repository()
        queue = expand(args.tickets, root)
    except SetupError as e:
        print(f"factory: {e}", file=sys.stderr)
        return 2
    ledger = Ledger(state / "ledger.tsv")
    done = ledger.done()

    if args.dry_run:
        for ticket in queue:
            print(f"skip   {ticket} (done in the ledger)" if ticket in done else f"run    {ticket}")
        print("claude -p <prompt> --agent maestro:maestro --output-format json", *claude_args)
        print(f"--- prompt for {queue[0]}:")
        print(PROMPT.format(ticket=queue[0], branch=branch))
        return 0

    if not shutil.which("claude"):
        print("factory: claude is not on PATH", file=sys.stderr)
        return 2
    (state / "logs").mkdir(parents=True, exist_ok=True)

    total_cost = 0.0
    for n, ticket in enumerate(queue, 1):
        label = f"[{n}/{len(queue)}] {ticket}"
        if ticket in done:
            print(f"{label}: done earlier, skipped")
            continue
        log = state / "logs" / f"{datetime.now():%Y%m%d-%H%M%S}-{os.getpid()}-{n}.log"
        print(f"{label}: running (log: {log})", flush=True)
        start = time.monotonic()
        status, reason, cost, session = run_session(
            PROMPT.format(ticket=ticket, branch=branch), claude_args, root, log, round(args.timeout * 60))
        if status == "done" and dirty(root):
            status, reason = "failed", "reported done but left uncommitted changes"
        if status == "done":
            passed, note = gate(ticket, root, state, log)
            if not passed:
                status = "failed"
            reason = note
        total_cost += cost or 0
        ledger.add(ticket=ticket, status=status, time=datetime.now().isoformat(timespec="seconds"),
                   cost_usd="" if cost is None else f"{cost:.4f}", session=session or "", log=str(log),
                   reason=reason)
        elapsed = round(time.monotonic() - start)
        print(f"{label}: {status} in {elapsed}s, {money(cost)}" + (f": {reason}" if reason else ""))
        if status != "done":
            handoff = git("rev-parse", "--path-format=absolute", "--git-path", "maestro-handoff.md", cwd=root)
            print(f"factory: stopped at {ticket}, {money(total_cost)} spent. Handoff: {handoff}")
            return 1
    print(f"factory: all {len(queue)} tickets done on {branch}, {money(total_cost)} spent. Next window: pr.")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
