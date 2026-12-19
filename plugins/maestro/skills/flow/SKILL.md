---
name: flow
description: Route an explicit Maestro workflow request.
disable-model-invocation: true
---

Read linked skills on demand. Respect scope and approvals; pause without one. With `maestro` on PATH, run `maestro stage <name>` as each stage starts, review included, and `maestro result pass|fail|blocked <summary>` after verify and review.

- No `docs/agents/issue-tracker.md`: offer [setup](../setup/SKILL.md).
- Unclear requirements: [refine](../refine/SKILL.md). Stop for refinement-only requests.
- Approved specs: [tasks](../tasks/SKILL.md). Stop for planning-only requests.
- Bugs, regressions: [diagnose](../diagnose/SKILL.md).
- Approved tasks or clear authorized fixes: [implement](../implement/SKILL.md), one at a time; it commits and reviews.
- Implemented changes: [verify](../verify/SKILL.md) for tickets with `checks`, else native /verify if available, else verify.
- Validation only: verify, then [review](../review/SKILL.md); end with results.

Failures return to implement; report stalls. Open one authorized PR per passing task with [pr](../pr/SKILL.md). Never merge.
