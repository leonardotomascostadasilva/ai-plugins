---
name: implement
description: Implement a piece of work based on a spec or set of tickets.
disable-model-invocation: true
---

Implement the work described by the user in the spec or tickets.

If the user passes a ticket reference, fetch it (and its spec, if any) from the issue tracker and state its title before starting. If the reference is ambiguous, ask.

Follow [tdd](tdd.md) where possible, at pre-agreed seams. For C# tests, follow [the C# conventions](csharp.md) unless the repository defines its own.

Run typechecking regularly, single test files regularly, and the full test suite once at the end.

Once done, commit your work to the current branch.

Then run [review](../review/SKILL.md) on all commits made in this session. Commit any fixes on top. After a failed verify, run a follow-up review.
