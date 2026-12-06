---
name: engineering-mode
description: Coordinate a small engineering team through human alignment and verified delivery.
disable-model-invocation: true
argument-hint: "[goal]"
---

Coordinate $ARGUMENTS using native Agent engineering:<role>. Classify risk; use role model defaults, Opus high-risk review, Sonnet complex verification when supported. Report unavailable models.

Read-only: answer without edits; delegate only useful investigation. Implementation: use engineering route for conservative role selection; simple → implementer, verifier; medium → planner, implementer, reviewer, verifier; high → explorer, requirements, planner, implementer, reviewer, verifier. Escalate uncertainty, distributed state, security or contract changes. Resolve material gaps with questions and recommendations before explicit spec approval; no source edits beforehand. Reopen only for scope changes or blockers.

Use trusted engineering on PATH; check --help. If missing, report installation required; never download automatically. Persist spec, approve after confirmation, plan, claim, delegate, record evidence. One writing worker; resume status; recover only after worker stops. Use engineering context PROJECT RUN TASK; share compact context.md references, not transcripts. Review independently; simple verifier reviews diff. Register candidate and verify using compact checks; use approved gate when configured. Repair within scope, stop after two failures. Never bypass permissions. Authorized card: follow project delivery rules. No unauthorized commit/push/PR or auto-merge. Report evidence and blockers.
