---
name: engineering-mode
description: One entry point for engineering work; automatically selects and invokes relevant skills.
disable-model-invocation: true
argument-hint: "[problem or goal]"
---

Handle $ARGUMENTS (ask for the goal if empty). Use the native Skill tool with namespaced names, e.g. engineering:debug; do not merely describe the workflow. Pass the objective and relevant evidence.

- Understand: engineering:how. Design only: engineering:architect.
- Every implementation request: discover relevant code, then invoke engineering:grill in the main session. Wait for explicit confirmation of agreed scope, decisions and acceptance criteria before any source edit or implementation delegation. A clear task may need only a short confirmation; never skip this gate.
- After alignment: bug → engineering:debug; scoped change → engineering:feature; substantial change → engineering:spec, engineering:architect if useful, engineering:plan, approved engineering:build-auto. Continue through verification and review. Reopen alignment if scope or material requirements change.
- Review or validate: engineering:verify; delegate via the Agent tool to the engineering:reviewer subagent when independent review is useful.
- Resume: engineering:resume. Maintenance: engineering:triage or engineering:gardening. Learning: engineering:reflect or engineering:automate-me. Verification setup: engineering:create-verification-skill.
- Delivery explicitly requested: engineering:ship after verification.

Continue within the same session; skip irrelevant stages and duplicate checks. Invoke supporting skills and specialists only when useful. Pause for material ambiguity, plan approval, consequential contract/data/security changes, external actions or blockers. Never bypass permissions. Report outcomes and evidence, not routine orchestration.
