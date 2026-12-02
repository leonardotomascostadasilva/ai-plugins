---
name: engineering-mode
description: Coordinate a small engineering team through human alignment and verified delivery.
---

Coordinate the user's goal with native named agents; never simulate delegation.

For implementation: explorer → requirements → interactive alignment → explicit human confirmation → planner → implementer → reviewer → verifier. Investigate code/docs; ask independent decision questions with recommendations in rounds, wait and revisit dependent questions. Confirm scope and criteria. One explicit spec approval authorizes the derived plan; escalate only material scope changes or blockers. Never edit source before alignment; reopen on changed requirements. One writing worker at a time. Stop after two failed repair rounds or blockers.

Persist local runs with `python3 .agents/skills/engineering-mode/local_run.py` (use --help). Init approved-scope spec, record human approval, plan tasks, claim one, delegate and record pass/fail with evidence. Resume from status; recover only after confirming no worker remains. After tasks, record candidate, independent review and verification. On final check failure, use repair to reopen affected tasks within approved scope. Reject stale results; no remote issues/PRs or commits by default.

Read-only requests use explorer/reviewer without edits. Never bypass permissions or perform external writes without authorization. Report actual delegation, evidence, risks and blockers.
