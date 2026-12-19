#!/usr/bin/env python3
"""Runs a build or test command, keeps its full output in a log and prints a
short digest: on success the summary lines, on failure the problem lines with
five lines of context, the summary and the last 15 lines. Exits with the
command's code.

Usage: python3 run.py <command> [args...]

Logs go to $(git rev-parse --git-path maestro-runs), or the temporary
directory outside git; the newest 50 are kept.
"""

import os
import subprocess
import sys
import tempfile
import time
from datetime import datetime
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from digest import digest  # noqa: E402


def log_dir():
    proc = subprocess.run(["git", "rev-parse", "--path-format=absolute", "--git-path", "maestro-runs"],
                          capture_output=True, text=True)
    if proc.returncode == 0 and proc.stdout.strip():
        return Path(proc.stdout.strip())
    return Path(tempfile.gettempdir()) / "maestro-runs"


def main(argv):
    if not argv:
        print("run.py: usage: run.py <command> [args...]", file=sys.stderr)
        return 2
    folder = log_dir()
    folder.mkdir(parents=True, exist_ok=True)
    log = folder / f"{datetime.now():%Y%m%d-%H%M%S}-{os.getpid()}.log"

    start = time.monotonic()
    with log.open("wb") as out:
        try:
            code = subprocess.run(argv, stdin=subprocess.DEVNULL, stdout=out, stderr=subprocess.STDOUT).returncode
        except FileNotFoundError:
            out.write(f"run.py: {argv[0]}: command not found\n".encode())
            code = 127
        except PermissionError:
            out.write(f"run.py: {argv[0]}: permission denied\n".encode())
            code = 126
    if code < 0:  # killed by a signal, reported the way a shell does
        code = 128 - code
    elapsed = round(time.monotonic() - start)

    for old in sorted(folder.glob("*.log"), key=lambda p: p.stat().st_mtime, reverse=True)[50:]:
        old.unlink(missing_ok=True)

    lines = log.read_bytes().decode("utf-8", errors="replace").splitlines()
    for line in digest(lines, ok=code == 0):
        print(line)
    print(f"run.py: exit {code} in {elapsed}s; full output ({len(lines)} lines): {log}")
    return code


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
