---
name: review
model: opus
description: Review a feature's whole branch once its tickets are done, fix the findings worth fixing and record the rest. Use after the last implement, in a fresh conversation.
---

Run in a fresh conversation: if this one implemented a ticket, tell the user to `/clear` and call `/maestro:review` again, and stop.

1. Read the `### Issue tracker` section of the project's `CLAUDE.md`; without it, tell the user to add one from the Maestro README's templates and stop. Check that every ticket of the feature is done; if not, name the open ones and stop.
2. Call the Skill tool for "code-review" with `--fix`, on the branch against the default branch.
3. Run the whole suite until it passes, and commit the fixes.
4. Save the findings as the review notes the tracker section names, each marked fixed or left, with why.

End with exactly these lines:

```
Done: <findings fixed and left, one line>
Next: /clear, then /maestro:pr
Open: <a finding for the user to decide, or none>
```
