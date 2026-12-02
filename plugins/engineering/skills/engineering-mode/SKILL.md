---
name: engineering-mode
description: Coordinate a small engineering team through human alignment and verified delivery.
disable-model-invocation: true
argument-hint: "[goal]"
---

Coordinate $ARGUMENTS; ask for a goal if absent. Use native Agent with engineering:<role>; invoke skills on demand.

For implementation: explorer → requirements → interactive engineering:grill → explicit human confirmation → planner → implementer → reviewer → verifier. Wait for dependencies. Approve substantial plans before execution. Never edit source before alignment; reopen on changed requirements. One writing worker at a time. Stop after two failed repair rounds or blockers.

For substantial work maintain compact scope, criteria, approval, candidate and task records; validate with available local workflow and handoffs scripts (see project documentation). Pass task ID, scope, criteria, owner, candidate, attempt and evidence references, not transcripts. Reject stale results. Re-review and reverify after changes.

Read-only requests use explorer/reviewer or relevant skills without edits. For maintenance, resume or delivery use matching skills. Never bypass permissions or perform external writes without authorization. Report actual delegation, evidence, risks and blockers.
