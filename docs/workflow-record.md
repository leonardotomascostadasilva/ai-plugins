# Cooperative workflow record

For substantial tasks keep a compact local JSON record with scope, criteria, phase, approval (scope_hash and actual human approval reference), candidate identifier, review and verification (candidate, status, evidence). Use scripts/workflow.py to check records. A changed scope or criteria invalidates approval; a changed candidate invalidates review and verification. Never invent approval or evidence.

The hash is computed by workflow.digest over {"scope": scope, "criteria": criteria}. The validator checks record consistency, not the authenticity of human approval or actual command execution. It is not a sandbox, hook, scheduler . Do not call this an enforced permission gate. Provider integration remain follow-up work.

Use `python scripts/workflow.py history.json --history` for an ordered array of snapshots. Start in alignment; require approval, planning, execution, review and verification in order. Reopen alignment on scope changes; return to execution for repairs. The history remains caller-supplied, not tamper-proof.
