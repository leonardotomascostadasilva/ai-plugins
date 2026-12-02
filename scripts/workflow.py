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


TRANSITIONS = {
    "alignment": {"approved", "blocked"},
    "approved": {"planning", "alignment", "blocked"},
    "planning": {"executing", "alignment", "blocked"},
    "executing": {"reviewing", "alignment", "blocked"},
    "reviewing": {"verifying", "executing", "alignment", "blocked"},
    "verifying": {"completed", "executing", "alignment", "blocked"},
    "blocked": {"alignment"},
    "completed": set(),
}

def validate_history(history):
    """Validate ordered snapshots; the caller still owns actual authorization."""
    if not isinstance(history, list) or not history:
        return ["nonempty history required"]
    errors = []
    previous = None
    for index, record in enumerate(history):
        problems = validate(record)
        if problems:
            errors.extend(f"step {index}: {p}" for p in problems)
            return errors
        phase = record["phase"]
        if previous is None:
            if phase != "alignment":
                errors.append("history must start in alignment")
        else:
            old = previous["phase"]
            if phase not in TRANSITIONS[old]:
                errors.append(f"invalid transition: {old} -> {phase}")
            if phase != "alignment" and any(record.get(k) != previous.get(k) for k in ("scope", "criteria")):
                errors.append("scope or criteria changed outside alignment")
            if phase not in {"alignment", "approved", "blocked"} and record.get("approval") != previous.get("approval"):
                errors.append("approval changed outside approval phase")
            if old in {"reviewing", "verifying"} and phase in {"verifying", "completed"} and record.get("candidate") != previous.get("candidate"):
                errors.append("candidate changed without returning to execution")
        if phase in {"reviewing", "verifying", "completed"} and not isinstance(record.get("candidate"), str):
            errors.append("candidate required for review and verification")
        previous = record
    return errors

if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("record", type=Path)
    parser.add_argument("--history", action="store_true")
    args = parser.parse_args()
    try:
        failures = (validate_history if args.history else validate)(json.loads(args.record.read_text(encoding="utf-8")))
    except (OSError, ValueError) as exc:
        failures = [str(exc)]
    for failure in failures:
        print(failure)
    print("FAIL" if failures else "PASS")
    raise SystemExit(bool(failures))
