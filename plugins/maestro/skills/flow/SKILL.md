---
name: flow
description: Route an explicit Maestro workflow request.
disable-model-invocation: true
---

Read each linked skill only when needed. Respect scope and existing approvals. Pause for missing approvals.

- Refinement, ideas or unclear requirements: [refine](../refine/SKILL.md). Stop for refinement-only requests.
- Approved features: [tasks](../tasks/SKILL.md). Stop for planning-only requests.
- Approved tasks or well-defined authorized fixes: [implement](../implement/SKILL.md), one at a time.
- Existing changes or completed implementation: run Claude’s native /verify when available, otherwise [verify](../verify/SKILL.md).

After verification passes, obtain independent review in a fresh context with only spec, task, criteria, diff, evidence and repository rules. Validation-only requests end with results, without edits.

For delivery, fix failures within scope, reverify and repeat review. Report blockers when stalled. Open one authorized PR per passing task. Never merge.
