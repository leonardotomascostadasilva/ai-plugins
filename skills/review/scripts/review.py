#!/usr/bin/env python3
"""The review skill's procedure, so the model reads one command instead of
shell blocks.

  review.py packet <fixed-point> [--follow-up]
      Writes the commit list and the whole diff since the fixed point,
      untracked files included, to one packet file in the git directory and
      prints its path. With --follow-up, and a review record whose first SHA is
      this fixed point and whose second is an ancestor of HEAD, the packet
      covers only what came after the reviewed HEAD. Exit 2 on a bad ref or an
      empty diff.
  review.py standards <full-fixed-point>
      Runs the checks of docs/agents/standards.md on the whole change, with
      MAESTRO_BASE, MAESTRO_DIFF and MAESTRO_CHANGED set, and prints the rule
      IDs the checks settle. Exit as check.py; 0 with a note when there is no
      checks block.
  review.py record <full-fixed-point>
      Writes "<fixed-point SHA> <HEAD SHA>" to the review record.

Everything lives in the git directory, never in the working tree.
"""

import os
import re
import subprocess
import sys
from pathlib import Path

VERIFY = Path(__file__).resolve().parents[2] / "verify" / "scripts"
sys.path.insert(0, str(VERIFY))
import check  # noqa: E402


class Fail(Exception):
    pass


def git(*args, check_ok=True):
    proc = subprocess.run(["git", *args], capture_output=True, text=True)
    if check_ok and proc.returncode != 0:
        raise Fail(proc.stderr.strip() or f"git {' '.join(args)} failed")
    return proc.stdout


def git_path(name):
    return Path(git("rev-parse", "--path-format=absolute", "--git-path", name).strip())


def sha(ref):
    try:
        return git("rev-parse", "--verify", "--quiet", f"{ref}^{{commit}}").strip()
    except Fail:
        raise Fail(f'"{ref}" does not name a commit')


def change(base, root):
    """The diff since base against the working tree, untracked files included."""
    diff = git("-C", root, "diff", "--merge-base", base)
    untracked = git("-C", root, "ls-files", "-z", "--others", "--exclude-standard").split("\0")
    for path in filter(None, untracked):
        # git diff --no-index exits 1 when the files differ, which is always here
        diff += git("-C", root, "diff", "--no-index", "--", "/dev/null", path, check_ok=False)
    return diff, [p for p in untracked if p]


def packet(fixed, follow_up):
    root = git("rev-parse", "--show-toplevel").strip()
    full = sha(fixed)
    base, mode = full, "full"
    record = git_path("maestro-reviewed")
    if follow_up:
        parts = record.read_text().split() if record.exists() else []
        if len(parts) == 2 and parts[0] == full and \
                subprocess.run(["git", "merge-base", "--is-ancestor", parts[1], "HEAD"]).returncode == 0:
            base, mode = parts[1], "follow-up"
        else:
            print("review.py: no usable review record for this fixed point; running a full review")
    diff, _ = change(base, root)
    if not diff.strip():
        raise Fail(f"no changes since {fixed}")
    commits = git("-C", root, "log", "--oneline", f"{base}..HEAD")
    out = git_path("maestro-review.diff")
    out.write_text(commits + diff)
    print(f"review.py: {mode} review since {base[:12]}, {len(commits.splitlines())} commits; packet: {out}")
    if mode == "follow-up":
        print(f"review.py: previous report: {Path(root) / '.maestro' / 'review.md'}")
    return 0


def standards(fixed):
    root = git("rev-parse", "--show-toplevel").strip()
    rules = Path(root) / "docs" / "agents" / "standards.md"
    if not rules.exists() or not re.search(r"^ {0,3}(`{3,}|~{3,})[ \t]*checks\b", rules.read_text(), re.M):
        print("review.py: no enforced standards (docs/agents/standards.md has no checks block)")
        return 0
    base = sha(fixed)
    diff, untracked = change(base, root)
    changed = git("-C", root, "-c", "core.quotePath=false", "diff", "--name-only", "--diff-filter=d",
                  "--merge-base", base).splitlines() + untracked
    diff_file, changed_file = git_path("maestro-standards.diff"), git_path("maestro-standards.changed")
    diff_file.write_text(diff)
    changed_file.write_text("\n".join(changed) + "\n")
    env = {**os.environ, "MAESTRO_BASE": base, "MAESTRO_DIFF": str(diff_file), "MAESTRO_CHANGED": str(changed_file)}
    code = subprocess.run([sys.executable, str(VERIFY / "check.py"), str(rules)], cwd=root, env=env).returncode
    if code in (0, 1):
        ids = [c["id"] for c in check.parse(rules.read_text())]
        settled = sorted({i.split("-", 1)[0].upper() for i in ids
                          if "-" in i and not i.split("-", 1)[1].startswith("partial")})
        print("review.py: rules settled by command: " + (", ".join(settled) if settled else "none"))
    return code


def record(fixed):
    out = git_path("maestro-reviewed")
    out.write_text(f"{sha(fixed)} {sha('HEAD')}\n")
    print(f"review.py: recorded the review in {out}")
    return 0


def main(argv):
    usage = "usage: review.py packet <fixed-point> [--follow-up] | standards <fixed-point> | record <fixed-point>"
    args = [a for a in argv if a != "--follow-up"]
    if len(args) != 2 or args[0] not in ("packet", "standards", "record"):
        print(f"review.py: {usage}")
        return 2
    try:
        if args[0] == "packet":
            return packet(args[1], "--follow-up" in argv)
        return {"standards": standards, "record": record}[args[0]](args[1])
    except Fail as e:
        print(f"review.py: {e}")
        return 2


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
