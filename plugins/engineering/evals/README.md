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
