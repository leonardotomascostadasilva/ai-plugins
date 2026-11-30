---
name: engineering-mode
description: Route software engineering requests to the smallest effective workflow.
disable-model-invocation: true
argument-hint: "[request]"
---

Handle $ARGUMENTS (ask for the goal if empty) using the smallest sufficient path:

- Explain or critique existing code: engineering:how.
- Feature or refactor: engineering:feature.
- Bug: engineering:debug.
- Ambiguous requirements: engineering:grill, then the appropriate workflow.
- Verify or review a change: engineering:verify; use engineering:reviewer for independent code review when warranted.

Invoke only relevant skills. Delegate bounded work when isolation or parallelism pays off; pass the objective, constraints, evidence and expected result, not the full conversation. Use the current agent for simple work. Keep the user informed of decisions and blockers, not routine steps. Never merge or deploy without authorization.
