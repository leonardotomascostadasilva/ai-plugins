#!/usr/bin/env python3
"""Maestro's orchestra: one small command to run the composer and the players
from any terminal tab, while it watches the subscription's usage. It spends no tokens itself.

  orchestra.py status [--probe]
      Where the work stands: branch, the subscription's 5-hour and 7-day
      windows (from the last session's reading; --probe refreshes it with a
      tiny haiku session), whether the budget lets a new ticket start, the
      factory's ledger and the handoff's next step.
  orchestra.py compose [topic]
      Opens the composer (claude --agent maestro:composer) in this terminal,
      for refine. Use another tab to play meanwhile.
  orchestra.py play <ticket>... [factory options] [-- <claude args>]
      Plays approved tickets one at a time through the factory, each in a
      fresh headless player session, pausing before the windows run out.

Needs Python 3.9 or later on macOS or Linux.
"""

import csv
import json
import os
import shutil
import subprocess
import sys
import time
from datetime import datetime
from pathlib import Path

HERE = Path(__file__).resolve().parent
FACTORY = HERE.parents[1] / "factory" / "scripts"
sys.path.insert(0, str(FACTORY))
import factory  # noqa: E402

MAX_FIVE_HOUR, WEEK_MARGIN = 0.8, 0.1


def git(*args):
    proc = subprocess.run(["git", *args], capture_output=True, text=True)
    return proc.stdout.strip() if proc.returncode == 0 else ""


def git_path(name):
    path = git("rev-parse", "--path-format=absolute", "--git-path", name)
    return Path(path) if path else None


def read_limits():
    path = git_path("maestro-factory/limits.json")
    try:
        return json.loads(path.read_text()) if path else None
    except (OSError, ValueError):
        return None


def probe():
    """Refreshes the window reading with the smallest session there is."""
    if not shutil.which("claude"):
        print("orchestra: claude is not on PATH")
        return None
    proc = subprocess.run(["claude", "-p", "Reply with OK.", "--model", "haiku", "--output-format", "stream-json",
                           "--verbose"], stdin=subprocess.DEVNULL, capture_output=True, text=True, timeout=120)
    for line in proc.stdout.splitlines():
        try:
            event = json.loads(line)
        except ValueError:
            continue
        if not isinstance(event, dict) or event.get("type") != "rate_limit_event":
            continue
        windows = (event.get("rate_limit_info") or {}).get("unifiedWindows")
        if windows:
            limits = {"observed": time.time(), **windows}
            path = git_path("maestro-factory/limits.json")
            if path:
                path.parent.mkdir(parents=True, exist_ok=True)
                path.write_text(json.dumps(limits))
            return limits
    print("orchestra: the probe got no usage reading")
    return None


def describe(limits):
    if not limits:
        return "unknown (no session has reported yet; try status --probe)"
    age = round((time.time() - limits.get("observed", 0)) / 60)
    parts = []
    for name, label in (("five_hour", "5h"), ("seven_day", "7d")):
        window = limits.get(name) or {}
        if window.get("resetsAt", 0) > time.time():
            reset = datetime.fromtimestamp(window["resetsAt"]).strftime("%a %H:%M")
            parts.append(f"{label} {factory.share(window)} (resets {reset})")
        else:
            parts.append(f"{label} reset since")
    return ", ".join(parts) + f"; read {age} min ago"


def handoff_next():
    try:
        root = subprocess.run(["git", "rev-parse", "--show-toplevel"], capture_output=True, text=True,
                              check=True).stdout.strip()
    except (OSError, subprocess.CalledProcessError):
        return None
    path = Path(root) / ".maestro" / "handoff.md"
    if not path.exists():
        return None
    lines, take = [], False
    for line in path.read_text().splitlines():
        if line.startswith("## "):
            take = line.strip() == "## Next"
            continue
        if take and line.strip():
            lines.append(line.strip())
    return " ".join(lines) or None


def status(args):
    if not git("rev-parse", "--show-toplevel"):
        print("orchestra: not inside a git repository")
        return 2
    limits = probe() if "--probe" in args else read_limits()
    print(f"branch:  {git('symbolic-ref', '--quiet', '--short', 'HEAD') or 'detached'}")
    print(f"usage:   {describe(limits)}")
    stop = factory.budget_stop(limits, MAX_FIVE_HOUR, WEEK_MARGIN)
    print(f"budget:  {'hold: ' + stop if stop else 'room for another ticket'}")
    ledger = git_path("maestro-factory/ledger.tsv")
    if ledger and ledger.exists():
        last = {}
        with ledger.open(newline="") as f:
            for row in csv.DictReader(f, delimiter="\t"):
                last[row["ticket"]] = row
        counts = {}
        for row in last.values():
            counts[row["status"]] = counts.get(row["status"], 0) + 1
        tokens = sum(int(r.get("tokens") or 0) for r in last.values())
        print("tickets: " + ", ".join(f"{n} {s}" for s, n in sorted(counts.items())) + f"; {tokens / 1000:.0f}k tokens")
        for ticket, row in last.items():
            if row["status"] != "done":
                print(f"         {row['status']}: {ticket}: {row.get('reason', '')}")
    else:
        print("tickets: none played yet")
    print(f"next:    {handoff_next() or 'no handoff yet'}")
    return 0


def compose(args):
    if not shutil.which("claude"):
        print("orchestra: claude is not on PATH")
        return 2
    stop = factory.budget_stop(read_limits(), MAX_FIVE_HOUR, WEEK_MARGIN)
    if stop:
        print(f"orchestra: note, the budget says hold: {stop}")
    os.execvp("claude", ["claude", "--agent", "maestro:composer", *args])


def play(args):
    return subprocess.run([sys.executable, str(FACTORY / "factory.py"), *args]).returncode


def main(argv):
    commands = {"status": status, "compose": compose, "play": play}
    if not argv or argv[0] not in commands:
        print(__doc__.split("\n\n", 1)[1].rsplit("\n\nNeeds", 1)[0])
        return 2
    return commands[argv[0]](argv[1:])


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
