---
name: flow
description: Route an explicit Maestro workflow request.
disable-model-invocation: true
---

Read linked skills only when needed. Respect scope and approvals; pause when one is missing. With `maestro` on PATH, run `maestro stage <name>` as each stage starts and `maestro result pass|fail|blocked <summary>` after verify and review.

- No `docs/agents/issue-tracker.md`: offer [setup](../setup/SKILL.md).
- Unclear requirements: [refine](../refine/SKILL.md). Stop for refinement-only requests.
- Approved specs: [tasks](../tasks/SKILL.md). Stop for planning-only requests.
- Bugs or regressions: [diagnose](../diagnose/SKILL.md).
- Approved tasks or clear authorized fixes: [implement](../implement/SKILL.md), one at a time.
- Completed changes: native /verify when available, else [verify](../verify/SKILL.md).
- Verified changes: [review](../review/SKILL.md).

Failures return to implement; report blockers when stalled. Validation-only requests end with results. Open one authorized PR per passing task with [pr](../pr/SKILL.md). Never merge.
