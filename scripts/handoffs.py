"""Validate a small sequential task ledger; no provider permissions are granted."""
import argparse
import json
from pathlib import Path

def nonempty(value):
    return isinstance(value, str) and bool(value.strip())

def validate(tasks):
    if not isinstance(tasks, list):
        return ["tasks must be a list"]
    errors, seen, done = [], set(), set()
    active = 0
    for task in tasks:
        if not isinstance(task, dict):
            errors.append("task must be an object")
            continue
        key = task.get("id")
        if not nonempty(key) or key in seen:
            errors.append("invalid or duplicate task id")
            continue
        seen.add(key)
        status = task.get("status")
        if status not in ("pending", "running", "passed", "failed", "blocked"):
            errors.append(f"{key}: invalid status")
        for field in ("scope", "owner", "candidate"):
            if not nonempty(task.get(field)):
                errors.append(f"{key}: missing {field}")
        criteria = task.get("criteria")
        if not isinstance(criteria, list) or not criteria or not all(map(nonempty, criteria)):
            errors.append(f"{key}: missing criteria")
        deps = task.get("depends_on", [])
        if not isinstance(deps, list) or not all(map(nonempty, deps)) or any(d == key or d not in seen for d in deps):
            errors.append(f"{key}: invalid dependency order")
        elif status in ("running", "passed") and not set(deps) <= done:
            errors.append(f"{key}: unresolved dependencies")
        attempt = task.get("attempt")
        if type(attempt) is not int or not 0 <= attempt <= 2:
            errors.append(f"{key}: retry budget exceeded")
        if status == "running":
            active += 1
        if status == "passed":
            result = task.get("result")
            if not isinstance(result, dict) or any(result.get(f) != task.get(f) for f in ("owner", "candidate", "attempt")) or not nonempty(result.get("evidence")):
                errors.append(f"{key}: missing or stale result")
            else:
                done.add(key)
    if active > 1:
        errors.append("only one running task is permitted")
    return errors

if __name__ == "__main__":
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("ledger", type=Path)
    try:
        errors = validate(json.loads(p.parse_args().ledger.read_text(encoding="utf-8")))
    except (OSError, ValueError) as exc:
        errors = [str(exc)]
    for error in errors:
        print(error)
    raise SystemExit(bool(errors))
