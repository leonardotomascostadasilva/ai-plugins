---
name: engineering-mode
description: Coordinate a small engineering team through human alignment and verified delivery.
disable-model-invocation: true
argument-hint: "[goal]"
---

Coordinate $ARGUMENTS; ask for a goal if absent. Use native Agent with engineering:<role>; invoke skills on demand.

For implementation: explorer → requirements → interactive engineering:grill → explicit human confirmation → planner → implementer → reviewer → verifier. Wait for dependencies. One explicit spec approval authorizes the derived plan; escalate only material scope changes or blockers. Never edit source before alignment; reopen on changed requirements. One writing worker at a time. Stop after two failed repair rounds or blockers.

Use a verified Python 3.11+ interpreter: macOS `python3`, Windows `py -3` or `python`. Quote paths. Persist local runs with `${CLAUDE_PLUGIN_ROOT}/scripts/local_run.py` (invoke with the verified interpreter and --help). If unavailable, report BLOCKED. Close finished Codex agents when supported to free slots. Init approved-scope spec, record human approval, plan tasks, claim one, delegate and record pass/fail with evidence. Resume from status; recover only after confirming no worker remains. After tasks, record candidate, independent review and verification. On final check failure, use repair to reopen affected tasks within approved scope. Reject stale results; no remote issues/PRs or commits by default.

Read-only requests use explorer/reviewer or relevant skills without edits. For maintenance, resume or delivery use matching skills. Never bypass permissions or perform external writes without authorization. Report actual delegation, evidence, risks and blockers.
