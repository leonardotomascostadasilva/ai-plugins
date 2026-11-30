"""Execute explicitly supplied local argv checks; emit machine-readable evidence."""
import argparse
import hashlib
import json
import subprocess
import time
from pathlib import Path

def run_checks(config, cwd, timeout):
    checks = config["checks"]
    if not isinstance(checks, list) or not checks:
        raise ValueError("checks must be a nonempty list")
    for check in checks:
        argv = check["argv"]
        if not isinstance(argv, list) or not argv or not all(isinstance(x, str) and x for x in argv):
            raise ValueError("argv must be a nonempty string list")
    results = []
    for check in checks:
        start = time.monotonic()
        try:
            p = subprocess.run(check["argv"], cwd=cwd, capture_output=True, timeout=timeout, shell=False)
            output = p.stdout + p.stderr
            result = {"status": "PASS" if p.returncode == 0 else "FAIL", "exit_code": p.returncode,
                      "output_sha256": hashlib.sha256(output).hexdigest(),
                      "output_tail": output[-4000:].decode("utf-8", errors="replace")}
        except (OSError, subprocess.TimeoutExpired) as exc:
            result = {"status": "BLOCKED", "reason": type(exc).__name__}
        results.append({"name": check["name"], "argv": check["argv"], "seconds": round(time.monotonic()-start, 3), **result})
    return results

def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("config", type=Path)
    parser.add_argument("--cwd", type=Path, required=True)
    parser.add_argument("--timeout", type=int, default=120)
    parser.add_argument("--execute", action="store_true", help="Confirm reviewed commands and trusted workspace")
    args = parser.parse_args()
    config = json.loads(args.config.read_text(encoding="utf-8"))
    if args.timeout <= 0:
        parser.error("timeout must be positive")
    if not args.execute:
        print(json.dumps(config, indent=2))
        return 2
    results = run_checks(config, args.cwd.resolve(strict=True), args.timeout)
    print(json.dumps(results, indent=2))
    return 0 if all(r["status"] == "PASS" for r in results) else 1

if __name__ == "__main__":
    raise SystemExit(main())
