---
name: setup
description: Configure a consumer repository once, under docs/agents - issue tracker, triage labels, domain docs, ADR location, coding standards and guard rails.
disable-model-invocation: true
---

Follow [the setup process](process.md). The seed templates it names live beside it.

Approve standards checks with `bash "${CLAUDE_SKILL_DIR}/../verify/scripts/check.sh" --approve docs/agents/standards.md`.
