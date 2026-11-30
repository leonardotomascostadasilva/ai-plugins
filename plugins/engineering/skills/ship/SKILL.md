---
name: ship
description: Prepare a reviewable commit or pull request backed by verification.
disable-model-invocation: true
---

Inspect branch, diff and unrelated changes. Require evidence for acceptance criteria and run engineering:verify if stale. Request independent review for risky changes. Summarize scope, checks, failures and risks. Commit or push only within explicit authorization; never include unrelated edits or secrets. Open a PR only when requested; do not merge or deploy without separate authorization. Stop on failed checks unless the user explicitly requests a draft with blockers disclosed.
