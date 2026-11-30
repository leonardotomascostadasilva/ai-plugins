---
name: verify
description: Verify changed behavior using actual build, tests and runtime evidence.
---

Identify acceptance criteria and candidate diff. Use the target project's verify-project skill if available; otherwise discover existing checks. Exercise affected failure paths. Delegate to engineering:verifier for nontrivial or high-risk changes. Report failed or missing checks and fix only when requested by the enclosing workflow.

For .NET, consult [verification reference](references/dotnet.md) when relevant.
