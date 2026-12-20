---
name: implement
description: Implement an approved ticket test-first, commit and review it. Maestro stage; only on request.
---

Implement the tickets the user describes.

If the user passes a ticket reference, fetch it (and its spec, if any) from the tracker in `docs/agents/issue-tracker.md` and state its title before starting. If the reference is ambiguous, ask.

Follow [tdd](tdd.md) where possible, at pre-agreed seams. For C# tests, follow [the C# conventions](csharp.md) unless the repository defines its own.

Rewrite unclear code instead of commenting it.

Typecheck and run single test files often, the full suite at the end, through `python3 "${CLAUDE_SKILL_DIR}/../verify/scripts/run.py" <command>`. Rerun a ticket's checks with `python3 "${CLAUDE_SKILL_DIR}/../verify/scripts/check.py" --only <id> <file>`.

Commit to the current branch, then invoke the review skill on this session's commits, unless the prompt says the review comes later (the factory reviews the whole branch after its last ticket). Commit fixes on top; after a failed verify, run a follow-up review.
