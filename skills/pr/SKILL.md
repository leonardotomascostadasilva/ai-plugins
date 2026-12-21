---
name: pr
model: sonnet
description: Commit the code-review fixes, push the feature branch and open its pull request to the default branch from the project's template, never merging it. Use after every ticket is done and /code-review has run.
---

1. Read the `### Issue tracker`, `### Git` and, if there is one, `### Pull requests` sections of the project's `CLAUDE.md`; without the tracker section, tell the user to add one from the Maestro README's templates and stop. If a ticket of the feature is not done, name it and stop.
2. If the working tree has changes (the fixes `/code-review --fix` left), run the whole suite until it passes and commit them as the code-review fixes.
3. Pick the body's template: the file the `### Pull requests` section names; else the repository's pull request template (`.github/pull_request_template.md`, `.github/PULL_REQUEST_TEMPLATE.md`, `docs/` or the root, any case); else this:

   ```markdown
   ## Summary
   <the spec's summary>

   ## Tickets
   <one line per ticket: its title and what it made work>

   ## Testing
   <the seams under test and how the suite was run>
   ```

   Fill the template's headings from the spec, the tickets and the branch's commits. Keep its headings and checklists; tick only what is true; leave a section empty, with a note why, rather than invent. Skip any section asking for secrets or credentials. Follow the `### Pull requests` section's other rules (title format, labels, reviewers, draft).
4. Push the branch and open the pull request to the default branch. Never merge it.
5. Record `PR: <url>` on the spec, as the tracker section says. Without a remote or `gh`, record nothing and say so under `Open:`.

End with exactly these lines:

```
Done: <the pull request opened, with its URL>
Next: the feature is done
Open: <a question or blocker for the user, or none>
```
