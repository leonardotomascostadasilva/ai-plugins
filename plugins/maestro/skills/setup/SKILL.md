---
name: setup
description: Configure a consumer repository once for Maestro, recording its issue tracker and domain docs layout.
disable-model-invocation: true
---

Explore first: git remotes, `AGENTS.md` or `CLAUDE.md`, `GLOSSARY.md` or `GLOSSARY-MAP.md`, ADR folders, `.scratch/` and any existing `docs/agents/`.

Present findings, then settle one section at a time, leading with the recommended answer:

1. **Issue tracker**: GitHub, GitLab, local markdown, or another described in a paragraph. Confirm the CLI reaches the repository.
2. **Domain docs**: single context by default; offer multi-context only when several exist.

Show drafts and let the user edit before writing [the files](trackers.md). Update an existing block in place. Rerun only to switch tracker or layout.
