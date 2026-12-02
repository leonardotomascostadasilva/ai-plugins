"""Run explicitly authorized local commands under one cooperative project lock."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import subprocess
import tempfile
import uuid

def run(project, commands, timeout=60):
    project = Path(project).resolve(strict=True)
    if not project.is_dir():
        raise ValueError("project must be a directory")
    if not isinstance(commands, list) or not commands or len(commands) > 3:
        raise ValueError("provide one initial attempt and at most two repairs")
    if any(not isinstance(cmd, list) or not cmd or any(not isinstance(a, str) or not a or "\0" in a for a in cmd) for cmd in commands):
        raise ValueError("each command must be an argv array")
    if type(timeout) is not int or not 1 <= timeout <= 3600:
        raise ValueError("invalid timeout")
    lock = project / ".engineering-worker.lock"
    token = uuid.uuid4().hex
    fd = os.open(lock, os.O_CREAT | os.O_EXCL | os.O_WRONLY, 0o600)
    try:
        with os.fdopen(fd, "w") as stream:
            stream.write(token)
        results = []
        for attempt, cmd in enumerate(commands):
            # A timeout or unexpected launch error blocks further attempts.
            try:
                proc = subprocess.run(cmd, cwd=project, shell=False, capture_output=True, timeout=timeout)
            except (OSError, subprocess.TimeoutExpired) as exc:
                return {"status": "BLOCKED", "attempts": results, "reason": type(exc).__name__}
            results.append({"attempt": attempt, "exit_code": proc.returncode,
                            "output_sha256": hashlib.sha256(proc.stdout + proc.stderr).hexdigest()})
            if proc.returncode == 0:
                return {"status": "PASS", "attempts": results}
        return {"status": "FAIL", "attempts": results}
    finally:
        if lock.read_text() == token:
            lock.unlink()

if __name__ == "__main__":
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("project", type=Path)
    p.add_argument("commands", type=Path)
    p.add_argument("--execute", action="store_true")
    p.add_argument("--timeout", type=int, default=60)
    args = p.parse_args()
    if not args.execute:
        p.error("review commands and explicitly pass --execute")
    try:
        result = run(args.project, json.loads(args.commands.read_text()), args.timeout)
    except (OSError, ValueError) as exc:
        result = {"status": "BLOCKED", "reason": str(exc)}
    print(json.dumps(result))
    raise SystemExit(0 if result["status"] == "PASS" else 1)
