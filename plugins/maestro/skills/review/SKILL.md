---
name: review
description: Review verified changes independently on two axes, repository standards and the specification.
disable-model-invocation: true
---

Pin the fixed point, usually the base branch, and confirm the diff is non-empty. Find the specification and every standards source as in [the review packet](packet.md).

Run two reviewers in parallel, each in a fresh context: the `reviewer` agent in Claude, fresh sessions in Codex. One checks **Standards**, the other **Spec**. Send each only its packet.

Report their findings under `## Standards` and `## Spec`, without merging or reranking. End with the findings count and worst issue per axis.

Review passes when neither axis has a hard finding. Otherwise return the findings to implement. Never edit files.
