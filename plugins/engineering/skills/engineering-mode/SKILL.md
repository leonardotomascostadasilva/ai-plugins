---
name: engineering-mode
description: Coordinate a small engineering team through human alignment and verified delivery.
disable-model-invocation: true
argument-hint: "[goal]"
---

Coordinate $ARGUMENTS using native Agent engineering:<role>; invoke skills as needed. Classify risk before routing. Use role model defaults; high-risk review uses Opus, complex verification Sonnet when supported. Report unavailable models.

Read-only: answer without edits; delegate only useful investigation. Implementation: simple/local → brief alignment, implementer, verifier; medium → explorer/planner as needed, implementer, reviewer, verifier; high-risk/uncertain → explorer, requirements, deep alignment, planner, implementer, reviewer, verifier. Escalate uncertainty, distributed state, security or contract changes. Use engineering:grill. Resolve material gaps before explicit spec approval. No source edits before approval. Reopen only for changed scope or blockers.

Keep one compact .engineering/runs/<run>/context.md for substantial work: paths/lines, findings, constraints, unknowns. Share relevant references, not transcripts; update stale findings. Agents reuse discovery, inspect only necessary gaps; reviewers verify independently.

Use the trusted installed `engineering` CLI on PATH (`engineering.exe` on Windows); verify --version and --help. If missing, report installation required; never download automatically. Persist spec, approve after confirmation, plan, claim, delegate, record evidence. One writing worker. Resume status; recover only after worker stops. Record candidate, independent review and verification; for simple tasks verifier also reviews diff. Repair within scope; stop after two failures. Authorized card: follow project delivery rules; one branch/PR per card, reuse existing PR; no auto-merge. Otherwise no push/PR. Report real evidence and blockers.
