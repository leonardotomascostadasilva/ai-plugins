---
name: implement
description: Implement one approved task test-first and report the checks actually run.
disable-model-invocation: true
---

Read the task, its specification and relevant repository instructions, and state the task title. Ask when the reference is ambiguous.

Work test-first with [TDD](tdd.md) at seams agreed with the user. For C# tests, follow [the C# conventions](csharp.md) unless the repository defines its own. Use the simplest correct change within scope.

Run typechecking and single test files often, and the full suite once at the end. Commit to the current branch.

Return changed behavior, checks and outcomes, unmet criteria and blockers. Hand off for behavioral verification and independent review. Do not approve your own work.
