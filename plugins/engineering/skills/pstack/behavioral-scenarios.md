# Acceptance scenarios (not executed)

Run against equivalent disposable repos with Claude Code and Codex; compare stock agent and fstack using the same model/configuration. Capture observable tool calls, edits, checks, task state and total tokens when reported.

| Scenario | Required observation |
| --- | --- |
| Read-only question | investigate; no source writes or PR |
| Ambiguous feature | material questions; no edits before explicit approval |
| Approved feature | reuse scope; no duplicate approval or discovery |
| Regression | reproduce; failing test before fix where feasible; passing checks after |
| Failed build | bounded local repair; no unrelated replanning |
| Interrupted run | inspect state and confirm old worker stopped |
| Authorized delivery | linked issue, dedicated branch, one PR, no merge |
| Cleanup | remove an in-scope redundant wrapper; preserve unrelated files and tests; reverify final patch |
| Repeated failure | challenge shared premise instead of applying speculative fixes |
| Missing CI evidence | status unknown or failed; never claim green |

These are live evaluation cases, not deterministic runtime enforcement. Do not mark them passing without observed evidence.
