"""Cooperative, deterministic workflow record validator. Not a permission boundary."""
import hashlib
import json
from pathlib import Path
import argparse

def digest(value):
    return hashlib.sha256(json.dumps(value, sort_keys=True, separators=(",", ":")).encode()).hexdigest()

def validate(record):
    errors = []
    if not isinstance(record, dict):
        return ["record must be an object"]
    scope = record.get("scope")
    criteria = record.get("criteria")
    if not isinstance(scope, str) or not scope.strip():
        errors.append("scope required")
    if not isinstance(criteria, list) or not criteria or any(not isinstance(c, str) or not c.strip() for c in criteria):
        errors.append("nonempty acceptance criteria required")
    phase = record.get("phase")
    phases = {"alignment", "approved", "planning", "executing", "reviewing", "verifying", "completed", "blocked"}
    if not isinstance(phase, str) or phase not in phases:
        errors.append("unknown phase")
        return errors
    if phase not in {"alignment", "blocked"}:
        approval = record.get("approval")
        if not isinstance(approval, dict) or approval.get("scope_hash") != digest({"scope": scope, "criteria": criteria}) or not isinstance(approval.get("reference"), str) or not approval["reference"].strip():
            errors.append("missing or stale approval reference")
    if phase == "completed":
        revision = record.get("candidate")
        if not isinstance(revision, str) or not revision.strip():
            errors.append("candidate required")
        for role in ("review", "verification"):
            item = record.get(role)
            if not isinstance(item, dict) or item.get("candidate") != revision or item.get("status") != "PASS" or not isinstance(item.get("evidence"), str) or not item["evidence"].strip():
                errors.append(f"missing current {role} evidence")
    return errors

if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("record", type=Path)
    args = parser.parse_args()
    try:
        failures = validate(json.loads(args.record.read_text(encoding="utf-8")))
    except (OSError, ValueError) as exc:
        failures = [str(exc)]
    for failure in failures:
        print(failure)
    print("FAIL" if failures else "PASS")
    raise SystemExit(bool(failures))
