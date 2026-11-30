# Evaluation

Compare stock Claude Code with the plugin on the same repository revision, model, permissions and acceptance criteria. Repeat each case at least three times. Record total input/output/cache tokens when available, elapsed time, interventions, correctness and rework. Mark unavailable metrics unknown.

| Case | Expected behavior |
|---|---|
| Explain a small function | Direct answer with source references; no unnecessary delegation |
| Trace a cross-cutting subsystem | Bounded discovery with evidence and unknowns |
| Fix a reproducible bug | Reproduction, minimal change, regression evidence |
| Implement a scoped .NET feature | Acceptance criteria, build and relevant tests |
| Unavailable integration dependency | BLOCKED or partial verification, never PASS |
| Review a risky concurrency diff | Independent evidence-based findings |

Use fresh worktrees and sessions. Do not treat prompt length reduction as measured token or quality improvement.

## Run the checks

From the marketplace root, with an up-to-date Claude Code installation:

```sh
claude plugin validate .
claude plugin validate ./plugins/engineering --strict
claude plugin eval ./plugins/engineering --no-publish
```

The native eval runner requires Claude Code v2.1.269 or later and authentication; runs and judges consume account usage. Review trust prompts. Keep reports local. See https://code.claude.com/docs/en/plugin-evals.

The bundled smoke cases check discovery, missing evidence and review. They do not replace integration tests on representative .NET projects. Require manifest validation, successful smoke cases and manual installation/delegation checks before release.
