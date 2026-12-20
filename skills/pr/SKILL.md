---
name: pr
model: sonnet
description: Push a reviewed feature branch and open its pull request to the default branch, never merging it. Use after review.
---

1. Read the `### Issue tracker` and `### Git` sections of the project's `CLAUDE.md`; without the tracker section, tell the user to add one from the Maestro README's templates and stop. Without review notes for the feature, tell the user to run `/maestro:review` first and stop.
2. Push the branch and open a pull request to the default branch. Its body: the spec's summary, then the review notes. Never merge it.
3. Add `PR: <url>` to the review notes. Without a remote or `gh`, write no `PR:` line and say so under `Open:`.

End with exactly these lines:

```
Done: <the pull request opened, with its URL>
Next: the feature is done
Open: <a question or blocker for the user, or none>
```
