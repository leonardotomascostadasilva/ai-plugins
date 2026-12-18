---
name: diagnose
description: Diagnosis loop for hard bugs and performance regressions.
disable-model-invocation: true
---

Follow [the diagnosis loop](phases.md). For C# regression tests, follow [the C# conventions](../implement/csharp.md) unless the repository defines its own.

With `maestro` on PATH, run the feedback loop, builds and suites as `maestro run -- <command>` (wrap pipes or `&&` chains in `sh -c '…'`). It keeps the full output in a log, prints only the failures, their context and the summary, and returns the command's exit code, so the loop's verdict survives. Open the log it names only when the digest is not enough.
