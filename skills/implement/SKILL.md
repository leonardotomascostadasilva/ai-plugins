---
name: implement
model: sonnet
description: Implement one ready ticket test-first, fixing failures until the suite passes, then commit it and mark it done. Use after refine, one ticket per conversation.
---

1. Read the `### Issue tracker` and `### Git` sections of the project's `CLAUDE.md`; without the tracker section, tell the user to add one from the Maestro README's templates and stop. Take the ticket the user names, or else the first ticket ready for an agent whose blockers are all done. Work on the branch the git section names.
2. Call the Skill tool for "tdd" on that one ticket. The approved spec and ticket are the approval: the spec's testing decisions confirm the seams, so do not ask again. Stop only for a decision neither settles, or a blocker you cannot clear.
3. When a test or the build fails, fix it and run again until the whole suite passes.
4. Commit the ticket and mark it done on the tracker. Write what the next ticket needs and this conversation would lose (a decision, a blocker) on the ticket, as the tracker section says.

End with exactly these lines:

```
Done: <the ticket and what it made work, one line>
Next: /clear, then /maestro:implement for the next ticket, or /maestro:review when every ticket is done
Open: <a question or blocker for the user, or none>
```
