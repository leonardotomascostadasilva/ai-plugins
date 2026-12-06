# Evidence-driven Ralph Loop

Invoke $ralph-loop in Codex or /pstack:ralph-loop in Claude Code. Reuse the approved autopilot configuration and existing run state.

```sh
engineering autopilot . my-run approved-config.json --execute
```

Explicit authorization is required for paid provider calls. The configuration must match the digest recorded in the approved specification. Existing tests cover cancellation before claim, bounded attempts, uncertain usage, changed regressions and budget persistence. Ctrl-C now propagates through the CLI context. Native signal/process-tree termination still requires an integration test on each supported OS.

This is a local adaptation, not exact Cursor hook parity. Do not delete state to cancel. Do not infer successful review from task completion.
