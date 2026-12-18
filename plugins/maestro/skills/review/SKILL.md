---
name: review
description: Review the changes since a fixed point on two axes, Standards and Spec, in parallel fresh-context sub-agents.
disable-model-invocation: true
---

Follow [the two-axis review](code-review.md). Start each sub-agent as the `maestro:reviewer` agent in Claude and as a fresh session in Codex.

For C# tests in a repository without test rules of its own, add [the C# conventions](../implement/csharp.md) to the standards sources.

Never edit tracked or working-tree files; the packet and review record live in the git directory.
