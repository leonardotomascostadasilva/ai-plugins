---
name: implement
description: Implement ready tickets test-first with the C# test conventions, fixing failures until the suite passes, then commit each and mark it done. One ticket per conversation, or several independent tickets in parallel subagents when the user asks. Use after refine.
---

1. Read the `### Issue tracker` and `### Git` sections of the project's `CLAUDE.md`; without the tracker section, tell the user to add one from the Maestro README's templates and stop. Work on the branch the git section names.
2. Choose the mode:
   - **One ticket** (the default): the ticket the user names, or else the first ticket ready for an agent whose blockers are all done. Follow [One ticket](#one-ticket).
   - **In parallel**, when the user asks for it or names several tickets: take the ready tickets whose blockers are all done and that do not block one another, at most three. If fewer than two qualify, say so and work one ticket. Follow [In parallel](#in-parallel).

## One ticket

1. Read [tdd.md](tdd.md) and follow it on that one ticket; in C#, also [csharp-tests.md](csharp-tests.md). The approved spec and ticket are the approval: the spec's testing decisions confirm the seams, so do not ask again. Stop only for a decision neither settles, or a blocker you cannot clear.
2. When a test or the build fails, fix it and run again until the whole suite passes.
3. Commit the ticket and mark it done on the tracker. Write what the next ticket needs and this conversation would lose (a decision, a blocker) on the ticket, as the tracker section says.

## In parallel

1. Read each chosen ticket and the spec yourself: a subagent may not see the tracker (a local `.scratch/` is not in its worktree).
2. Start one subagent per ticket, all at once, each with `isolation: "worktree"` so they never share a working tree. Give each its ticket and the spec in full, the project's `### Git` section, the full paths of this skill's `tdd.md` and, in C#, `csharp-tests.md`, and this task: follow those files on that ticket; the spec and ticket approve the seams; fix failures until the whole suite passes; commit in its worktree; report the branch, the commit and any decision or blocker. It must not touch the tracker.
3. As each reports, merge its branch into the feature branch, one at a time. On a conflict, resolve it keeping both tickets' behaviour; if that needs a decision, stop and ask.
4. Run the whole suite on the feature branch and fix it until it passes.
5. Mark each merged ticket done on the tracker, with what its subagent reported for the next session. A ticket whose subagent failed stays ready; say why under `Open:`.

Inside a Claude Code project, the user can instead ask the project to start one thread per independent ticket, each running `/maestro:implement <ticket>`.

End with exactly these lines:

```
Done: <the tickets and what they made work, one line>
Next: /clear, then /maestro:implement for the next ticket, or /code-review --fix when every ticket is done
Open: <a question or blocker for the user, or none>
```
