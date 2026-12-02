# Responsibility audit

The main session owns alignment, sequencing and approval. Agents own isolated outcomes; skills describe reusable methods.

- feature: standalone scoped implementation; within engineering-mode, the implementer owns code changes, not the main session.
- build-auto: standalone execution of an approved plan; do not run a second implementation loop inside engineering-mode.
- spec: approved goal, non-goals, constraints and criteria; no implementation.
- plan: ordered slices and dependencies; the planner agent owns this outcome in the team.
- verify: verification methodology; the independent verifier owns execution evidence.

Keep all six roles. Claude agent bodies are canonical; Codex developer_instructions must match exactly. CI detects drift. Tool declarations remain provider-specific and do not imply identical sandbox guarantees. Keep approval and verification explicit. No additional agent or skill is needed for these overlaps.
