---
name: flow
description: Route an explicit Maestro workflow request.
disable-model-invocation: true
---

Read each linked skill only when needed. Respect scope and approvals; pause when one is missing.

- No `docs/agents/issue-tracker.md`: offer [setup](../setup/SKILL.md).
- Ideas or unclear requirements: [refine](../refine/SKILL.md). Stop for refinement-only requests.
- Approved specs: [tasks](../tasks/SKILL.md). Stop for planning-only requests.
- Bugs, failures or regressions: [diagnose](../diagnose/SKILL.md).
- Approved tasks or clear authorized fixes: [implement](../implement/SKILL.md), one at a time.
- Completed changes: Claude's native /verify when available, otherwise [verify](../verify/SKILL.md).
- Verified changes: independent review in a fresh context with only spec, task, criteria, diff, evidence and repository rules.

Failed verification or review returns to implement; report blockers when stalled. Validation-only requests end with results, without edits. Open one authorized PR per passing task. Never merge.
