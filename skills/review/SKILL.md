---
name: review
description: Two-axis review (Standards and Spec) of changes since a fixed point. Maestro stage; only on request.
---

Follow [the two-axis review](code-review.md). Start each sub-agent as the `maestro:reviewer` agent.

For C# tests in a repository without test rules of its own, add [the C# conventions](../implement/csharp.md) to the standards sources.

Enforced standards run with `python3 "${CLAUDE_SKILL_DIR}/../verify/scripts/check.py"`.

Never edit tracked or working-tree files; the packet and review record live in the git directory.
