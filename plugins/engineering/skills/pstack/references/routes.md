# Intent routes

Choose one primary playbook. If the goal changes, record why and hand off only remaining work. Do not restart the completed steps.

| Intent | Playbook |
| --- | --- |
| Understand, evaluate or explain without edits | [Investigation](../playbooks/investigate.md) |
| New or changed behavior | [Feature](../playbooks/feature.md) |
| Reproducible defect | [Bug fix](../playbooks/bugfix.md) |
| Preserve behavior while simplifying structure | [Refactoring](../playbooks/refactor.md) |
| Improve measured performance | [Perf issue](../playbooks/performance.md) |
| Continue approved backlog autonomously | [Autonomous run](../playbooks/autopilot.md) |
| Existing PR or CI follow-up | [PR follow-up](../playbooks/babysit.md) |
| Take over or continue an interrupted session | [Session pickup](../playbooks/resume.md) |

These are routes, not sequential stages. The named file owns execution. A read-only investigation never creates a PR. A resumed session inherits the prior route rather than re-entering alignment by default.
