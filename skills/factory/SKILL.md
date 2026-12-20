---
name: factory
description: Run approved tickets one at a time, each in a fresh headless session, so the user never has to /clear between them. Maestro stage; only on request.
---

The factory runs each ticket's implement and verify in its own `claude -p --agent maestro:player` session and stops at the first ticket that does not end done. Once every ticket is done, one more session reviews the whole branch, fixes what it can and the factory reruns every ticket's checks; `--no-review` skips it, and a rerun skips a review already done at the current commit. A ticket counts as done only when its session says so, it leaves nothing uncommitted, and the factory's own run of `check.py` on its `checks` block passes. Use it only for tickets the user approved, with their `checks`.

It also guards the user's subscription: before each ticket it reads the 5-hour and 7-day windows the last session reported and pauses (exit 3) while the 5-hour window is at or above `--max-five-hour` (0.8) or the week is used more than `--week-margin` (0.1) ahead of its elapsed time. Rerunning the same command later resumes; `--no-budget` turns the guard off.

Before starting, confirm:

- the tickets are published, and their order puts blockers first;
- the current branch is a work branch, not the default one, and tracked changes are committed;
- headless sessions can run what the tickets need. They cannot answer permission prompts, so the repository's or user's settings must allow the build and test commands, or the user picks a permission mode after `--`.

Show the plan with `python3 "${CLAUDE_SKILL_DIR}/scripts/factory.py" --dry-run <tickets>`, then give the user the command without `--dry-run`, with absolute paths, to run in their terminal:

```sh
python3 <absolute path of scripts/factory.py> <ticket files, a ticket directory or issue numbers> [--timeout MIN] [--max-five-hour F] [--week-margin F] [--no-budget] [--no-review] [-- <claude args>]
```

Run it yourself only when the user asks, in the background, and wait for it to end. Either way, end this window then: write the handoff with "factory running" under Next, and tell the user to run `/clear` and say continue once it finishes.

When the user comes back, read the ledger at `$(git rev-parse --git-path maestro-factory/ledger.tsv)` and the handoff the last ticket wrote. Report each ticket's result, its tokens and the subscription windows it left (5-hour and 7-day use). For a blocked ticket, bring the decision to the user; rerunning the same command resumes and skips the tickets already done. When all are done, the next window is pr.
