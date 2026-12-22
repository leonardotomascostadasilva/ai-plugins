---
name: implement
description: Implement the change agreed in this conversation together with its tests, following the C# test conventions, then run the suite and commit. Use after refine, in the same conversation, in English or Portuguese ("implement", "implementar", "pode implementar").
---

Implement what this conversation settled; with no refinement in it, look for a saved one at `.scratch/refine-*.md`: read the one the user names or that matches their request, or, if they named nothing, the only one there (with several, ask which). With none, implement the user's request. Asking for this is the approval: stop only for a decision that is still open or a blocker you cannot clear. Talk in the language the user wrote in.

Work in this conversation, without subagents, and do not re-read files you already know. Change only what was agreed.

1. **Branch.** Follow the project's `CLAUDE.md` for git. Without a rule there, never commit to the default branch: create `feature/<slug>` first.
2. **Code and tests together**, one behaviour at a time. In C#, read [csharp-tests.md](csharp-tests.md) before the first test. While working, run only the affected tests.
   - Test behaviour through public interfaces, so that a refactor does not break the test.
   - Take expected values from a known literal, never by recomputing them the way the code does.
   - Mock only system boundaries (external APIs, time, sometimes the database), never your own classes.
   - For a bug fix, write the failing test first.
   - When removing code, remove the tests that covered only it, and do not write tests that something no longer exists.
3. **Whole suite**, once at the end. Fix what the change broke and run it again. If a failure was there before the change, leave it and report it.
4. **Commit**, staging only this change's files, never `.scratch/`. If you worked from a saved refinement, delete its file after the commit.

Stop there: push and open a pull request only when the user asks. Then fill the repository's pull request template if it has one, ticking only what is true, and never merge.

End with:

```
Done: <what works now, and the suite's result, one line>
Next: ask me to open the PR, in this same conversation
Open: <a question or blocker for the user, or none>
```
