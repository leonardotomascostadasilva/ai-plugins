# Evidence-driven Ralph Loop

Invoke $ralph-loop in Codex or /maestro:ralph-loop in Claude Code. Reuse the approved autopilot configuration and existing run state.

```sh
engineering autopilot . my-run approved-config.json --execute
```

Explicit authorization is required for paid provider calls. The configuration must match the digest recorded in the approved specification. Existing tests cover cancellation before claim, bounded attempts, uncertain usage, changed regressions and budget persistence. Ctrl-C now propagates through the CLI context. Native signal/process-tree termination still requires an integration test on each supported OS.

This is a local adaptation, not exact Cursor hook parity. Do not delete state to cancel. Do not infer successful review from task completion.

## Recovery without resetting budget

After Ctrl-C, first confirm the provider and any child workers have stopped. Inspect the run status, attempt evidence and autopilot.json. For a known-usage interrupted attempt, record explicit recovery using `engineering run PROJECT RUN recover --task TASK --attempt N --confirm --evidence "worker stopped; reviewed attempt evidence"`, then resume the exact approved configuration. Recovery consumes an attempt; existing observed usage is retained. Never clear uncertain usage or a stale lock automatically. If usage cannot be established, start a newly approved run with a conservative budget. The offline cancellation/recovery test uses a test-only runner; native process-tree termination remains unverified.
