---
name: implement
description: Implement an approved ticket or fix test-first, then commit and review it. Maestro stage.
---

Implement the spec or tickets the user describes.

If the user passes a ticket reference, fetch it (and its spec, if any) from the issue tracker and state its title before starting. If the reference is ambiguous, ask.

Follow [tdd](tdd.md) where possible, at pre-agreed seams. For C# tests, follow [the C# conventions](csharp.md) unless the repository defines its own.

Typecheck and run single test files often, the full suite at the end, through `sh ${CLAUDE_SKILL_DIR}/../verify/scripts/run.sh <command>`. Rerun a ticket's checks with `bash ${CLAUDE_SKILL_DIR}/../verify/scripts/check.sh --only <id> <file>`.

Commit to the current branch, then run [review](../review/SKILL.md) on this session's commits. Commit fixes on top; after a failed verify, run a follow-up review.
