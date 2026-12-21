---
name: implement
description: Implement ready tickets test-first with the C# test conventions, fixing failures until the suite passes, then commit each and mark it done. Runs the independent ready tickets in parallel subagents on its own, or one ticket when only one is ready or the user names one. Use after refine, when asked in English or Portuguese ("implement", "implementar", "implemente o próximo ticket", "em paralelo").
---

1. Read the `### Issue tracker` and `### Git` sections of the project's `CLAUDE.md`; without the tracker section, tell the user to add one from the Maestro README's templates and stop. Work on the branch the git section names.
2. Choose the mode yourself, without asking. Find the frontier: the tickets ready for an agent whose blockers are all done.
   - **In parallel** (the default): when two or more frontier tickets do not block one another, take them, at most three, and follow [In parallel](#in-parallel). If the user named several tickets, take those instead. Say in one line which tickets run together.
   - **One ticket**: when only one ticket is on the frontier, when the user names a single ticket, or when the user asks for one at a time ("one at a time", "um de cada vez", "sequencial"). Take that ticket, or else the first on the frontier, and follow [One ticket](#one-ticket).

Talk to the user in the language they wrote in. "In parallel" and "em paralelo" mean the same; with neither, the default above still applies.

## One ticket

1. Read [tdd.md](tdd.md) and follow it on that one ticket; in C#, also [csharp-tests.md](csharp-tests.md). The approved spec and ticket are the approval: the spec's testing decisions confirm the seams, so do not ask again. Stop only for a decision neither settles, or a blocker you cannot clear.
2. When a test or the build fails, fix it and run again until the whole suite passes.
3. Commit the ticket and mark it done on the tracker. Write what the next ticket needs and this conversation would lose (a decision, a blocker) on the ticket, as the tracker section says.

## In parallel

1. Read each chosen ticket and the spec yourself: a subagent may not see the tracker (a local `.scratch/` is not in its worktree).
2. Start one subagent per ticket, all at once, each with `isolation: "worktree"` so they never share a working tree. Give each its ticket and the spec in full, the project's `### Git` section, the full paths of this skill's `tdd.md` and, in C#, `csharp-tests.md`, and this task: follow those files on that ticket; the spec and ticket approve the seams; fix failures until the whole suite passes; commit in its worktree; report the branch, the commit and any decision or blocker. It must not touch the tracker.
   If `isolation: "worktree"` is refused by a permission rule, respect it: do not create worktrees another way. Tell the user in one line that parallel work needs worktrees and that a permission rule blocked them, then work the first ticket as in [One ticket](#one-ticket). If instead the environment cannot isolate (the option is missing or fails), create the worktrees yourself: one `git worktree add <path> -b <branch>` per ticket, beside the repository and from the feature branch, then start the subagents without isolation, giving each its worktree's full path and telling it to work and commit only there. If that fails too, say why in one line and work the first ticket. Remove the worktrees you created once their branches are merged.
3. As each reports, merge its branch into the feature branch, one at a time. On a conflict, resolve it keeping both tickets' behaviour; if that needs a decision, stop and ask.
4. Run the whole suite on the feature branch and fix it until it passes.
5. Mark each merged ticket done on the tracker, with what its subagent reported for the next session. A ticket whose subagent failed stays ready; say why under `Open:`.
6. Look at the frontier again. If this wave unblocked two or more tickets that do not block one another, and no ticket in this wave failed, run them as the next wave from step 1. Otherwise stop: a single ready ticket belongs to a fresh conversation.

Inside a Claude Code project, the user can instead ask the project to start one thread per independent ticket, each running `/maestro:implement <ticket>`; a skill cannot start those threads itself.

End with exactly these lines:

```
Done: <the tickets and what they made work, one line>
Next: /clear, then /maestro:implement for the next ticket, or /code-review --fix when every ticket is done
Open: <a question or blocker for the user, or none>
```
