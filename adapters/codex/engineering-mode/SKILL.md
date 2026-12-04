---
name: engineering-mode
description: Coordinate a small engineering team through human alignment and verified delivery.
---

Coordinate the goal using native named agents; never simulate delegation. Classify risk before routing.

Read-only: answer without edits; delegate only useful investigation. Implementation: simple/local → brief alignment, implementer, verifier; medium → explorer/planner as needed, implementer, reviewer, verifier; high-risk/uncertain → explorer, requirements, deep alignment, planner, implementer, reviewer, verifier. Escalate uncertainty, distributed state, security or contract changes. Investigate facts; question independent decisions in rounds with recommendations, then challenge failure cases and contradictions. Resolve material gaps before explicit spec approval. No source edits before approval. Reopen only for changed scope or blockers.

Keep one compact .engineering/runs/<run>/context.md for substantial work: paths/lines, findings, constraints, unknowns. Share relevant references, not transcripts; update stale findings. Agents reuse discovery, inspect only necessary gaps; reviewers verify independently.

Use the installed `.agents/skills/engineering-mode/engineering` (`.exe` on Windows); quote paths, verify --version and --help. If missing, report installation required; never download automatically. Persist spec, approve after confirmation, plan, claim, delegate, record evidence. One writing worker. Resume status; recover only after worker stops. Close finished agents. Record candidate, independent review and verification; for simple tasks verifier also reviews diff. Repair within scope; stop after two failures. Authorized card: follow project delivery rules; one branch/PR per card, reuse existing PR; no auto-merge. Otherwise no push/PR. Report real evidence and blockers.
