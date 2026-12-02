---
name: create-verification-skill
description: Discover and document how to verify a target project's real behavior.
---

Inspect existing CI, tests, startup commands and local dependencies. Propose a project-local .claude/skills/verify-project/SKILL.md with safe setup, checks, failure paths, evidence and cleanup. Put feature-specific checks in references only when useful. Confirm the destination and commands with the user before writing or running them. Never invent commands or target production. Mark untested steps explicitly. Use one responsibility and a short description; keep the skill under 130 words and 1100 characters, including metadata. Move optional details to references. Prefer reuse; do not add agents without a distinct boundary.
