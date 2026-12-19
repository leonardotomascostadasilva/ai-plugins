---
name: factory
description: Run approved tickets one at a time, each in a fresh headless session, so the user never has to /clear between them. Maestro stage; only on request.
---

The factory runs each ticket's implement, verify and review in its own `claude -p --agent maestro:maestro` session and stops at the first ticket that does not end done. Use it only for tickets the user approved, with their `checks`.

Before starting, confirm:

- the tickets are published, and their order puts blockers first;
- the current branch is a work branch, not the default one, and tracked changes are committed;
- headless sessions can run what the tickets need. They cannot answer permission prompts, so the repository's or user's settings must allow the build and test commands, or the user picks a permission mode after `--`. The guard hook still refuses commits and pushes on the default branch.

Show the plan with `bash "${CLAUDE_SKILL_DIR}/scripts/factory.sh" --dry-run <tickets>`, then give the user the command without `--dry-run`, with absolute paths, to run in their terminal:

```sh
bash <absolute path of scripts/factory.sh> <ticket files, a ticket directory or issue references> [-- <claude args>]
```

Run it yourself only when the user asks, in the background, and wait for it to end. Either way, end this window then: write the handoff with "factory running" under Next, and tell the user to run `/clear` and say continue once it finishes.

When the user comes back, read the ledger at `$(git rev-parse --git-path maestro-factory/ledger.tsv)` and the handoff the last ticket wrote. Report each ticket's result. For a blocked ticket, bring the decision to the user; rerunning the same command resumes and skips the tickets already done. When all are done, the next window is pr.
