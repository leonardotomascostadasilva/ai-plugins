---
name: pr
description: Push the feature branch and open its pull request from the project's template, or, when the pull request is already open, commit and push the code-review fixes to it. Never merges. Use after implement, and again after /code-review --fix ("abrir o PR", "criar o PR", "subir as correções").
---

Follow the project's `CLAUDE.md` for git and pull requests (title format, labels, reviewers, draft). Never merge, and never push to the default branch: if you are on it, stop and say so.

Check whether the current branch already has an open pull request.

## No pull request yet

1. If the change has uncommitted files (`.scratch/` never counts), run the affected tests and commit them. Do not run the whole suite again if it passed in this conversation and nothing changed since.
2. Fill the body from this conversation and the branch's commits. Use the template `CLAUDE.md` names; else the repository's (`pull_request_template.md` in `.github/`, `docs/` or the root, any case, or a file in `.github/PULL_REQUEST_TEMPLATE/`); else `## Summary` and `## Testing`. Keep the template's headings and checklists, tick only what is true, and leave a section empty with a note rather than invent. Skip any section asking for secrets.
3. Push the branch and open the pull request to the default branch.

## Pull request already open

The working tree holds the fixes from `/code-review --fix`.

1. Run the whole suite and fix it until it passes.
2. Commit the fixes, never `.scratch/`, and push to the same branch. Change the body only if the fixes made it wrong.

End with:

```
Done: <the pull request opened or updated, with its URL>
Next: <after opening: /clear, then /code-review --fix, then /maestro:pr if it changed anything; after updating: nothing, the feature is done>
Open: <a question or blocker for the user, or none>
```
