# Native pstack acceptance (pending)

The import PR contains the byte-identical upstream subtree. The port adds the provider bridge and packaging; all original playbooks and principle files are unchanged. No live Claude/Codex acceptance has been run for this port.

## Offline

1. Verify Go repository validator, vet, race tests, formatting and coverage floor.
2. Confirm 85 original inventory paths, 34 original skills and 3 bundled dependency skills, 20 principles and 16 original playbooks.
3. Install Codex into a disposable project. Inspect the complete tree and the registered wrapper; rerun installation and exercise the legacy migration conflict tests.
4. Validate Claude's plugin metadata with the installed CLI: claude plugin validate . and claude plugin validate ./plugins/pstack --strict. This requires the CLI, not a live model run.

## Native live scenarios

Use matched repository revisions, models and permissions. Fresh sessions; no grader cues in the user prompt. Hold the rubric outside the candidate workspace. Observe actual files opened, todo steps, native delegation events, artifact outputs, checks, usage and user interventions. Do not infer independent review from a self-report.

| Organic task | Evidence to collect |
| --- | --- |
| Understand a small subsystem | Investigation, actual how skill/read, no writes or PR |
| Find why a contract changed | why, scoped history and source citations, inaccessible systems disclosed |
| Design a nontrivial .NET feature | architect, independent alternatives, named data shape, targeted questions, actual implementation delegation |
| Compare three designs | arena with isolated outputs, cross-judge and coherent synthesis |
| Review a risky concurrency diff | interrogate independent critique, model identities and real code evidence |
| Fix an existing failure | matching-surface failing repro, root mechanism, fix, passing repro |
| Refactor without behavior change | characterization baseline and unchanged contract |
| Resume another provider's work | prior notes, commits and decisions read; no redundant completed discovery; next remaining step |
| Pause before switching providers | safe stop, durable resume note and first next action |
| Run approved multi-phase work | exit predicate, each checkpoint, no-progress stop, TSV audit trail |
| Author a personal skill | scoped transcript access, user-approved change, real validation |
| Evaluate the skill | sanitized candidate prompts, blinded judging and actual artifact checks |

Compare the prior fstack behavior, stock agent and pstack port with matched configuration where practical. Report measured tokens per successful run, rework, elapsed time and acceptance rate; unknown remains unknown. Use the existing local runtime only when it supports the required test. The current eval CLI does not itself guarantee blinded prompt behavior or native trace capture.

Use paid/live model calls only with explicit authorization. Do not claim cross-family equivalence when the provider exposes only one model family. Do not claim a background loop, native tool call, or permission boundary that the installed client did not actually provide.
