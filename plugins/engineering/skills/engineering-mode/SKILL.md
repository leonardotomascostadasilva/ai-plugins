---
name: engineering-mode
description: One entry point for engineering work; automatically selects and invokes relevant skills.
disable-model-invocation: true
argument-hint: "[problem or goal]"
---

Handle $ARGUMENTS (ask for the goal if empty). Use the native Skill tool with namespaced names, e.g. engineering:debug; do not merely describe the workflow. Pass the objective and relevant evidence.

- Understand: engineering:how. Design only: engineering:architect.
- Bug: engineering:debug. Scoped change: engineering:feature.
- Substantial change: engineering:grill if needed, engineering:spec, engineering:architect if design matters, engineering:plan. After approval, invoke engineering:build-auto and continue through verification and review.
- Review or validate: engineering:verify; delegate via the Agent tool to the engineering:reviewer subagent when independent review is useful.
- Resume: engineering:resume. Maintenance: engineering:triage or engineering:gardening. Learning: engineering:reflect or engineering:automate-me. Verification setup: engineering:create-verification-skill.
- Delivery explicitly requested: engineering:ship after verification.

Continue within the same session; skip irrelevant stages and duplicate checks. Invoke supporting skills and specialists only when useful. Pause for material ambiguity, plan approval, consequential contract/data/security changes, external actions or blockers. Never bypass permissions. Report outcomes and evidence, not routine orchestration.
