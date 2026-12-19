---
name: implement
description: Implement a piece of work based on a spec or set of tickets.
disable-model-invocation: true
---

If the user passes a ticket reference, fetch it (and its spec, if any) from the issue tracker and state its title before starting. If the reference is ambiguous, ask.

Follow [tdd](tdd.md) where possible, at pre-agreed seams. For C# tests, follow [the C# conventions](csharp.md) unless the repository defines its own.

Rewrite unclear code instead of commenting it.

Typecheck and run single test files often, the full suite at the end, via `maestro run --` if on PATH. Rerun checks with `maestro check --only <id> <file>`.

Commit to the current branch, then run [review](../review/SKILL.md) on this session's commits. Commit fixes on top; after a failed verify, run a follow-up review.
