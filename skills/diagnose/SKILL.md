---
name: diagnose
description: Diagnosis loop for hard bugs and regressions. Maestro stage; only on request.
---

Follow [the diagnosis loop](phases.md). For C# regression tests, follow [the C# conventions](../implement/csharp.md) unless the repository defines its own.

Run the feedback loop, builds and suites as `python3 "${CLAUDE_SKILL_DIR}/../verify/scripts/run.py" <command>` (wrap pipes or `&&` chains in `sh -c '…'`). It keeps the full output in a log, prints only the failures, their context and the summary, and returns the command's exit code, so the loop's verdict survives. Open the log it names only when the digest is not enough.
