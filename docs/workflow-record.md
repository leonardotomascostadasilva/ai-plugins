# Cooperative workflow record

For substantial tasks keep a compact local JSON record with scope, criteria, phase, approval (scope_hash and actual human approval reference), candidate identifier, review and verification (candidate, status, evidence). Use scripts/workflow.py to check records. A changed scope or criteria invalidates approval; a changed candidate invalidates review and verification. Never invent approval or evidence.

The hash is computed by workflow.digest over {"scope": scope, "criteria": criteria}. The validator checks record consistency, not the authenticity of human approval or actual command execution. It is not a sandbox, hook, scheduler or transition-history validator. Do not call this an enforced permission gate. Provider integration and persistent transition history remain follow-up work.
