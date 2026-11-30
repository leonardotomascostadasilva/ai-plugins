---
name: build-auto
description: Execute an approved implementation plan with verification between slices.
disable-model-invocation: true
---

Require an agreed plan and scope; stop if missing. Execute ready slices in dependency order using engineering:tdd when suitable and engineering:verify after each. Update the agreed plan with status and evidence, and use engineering:checkpoint for long work. Retry evidenced failures at most twice per slice; stop on blockers, scope changes or failed checks. Never mark blocked work complete. Review the final diff. No commit, push, merge or deploy without authorization.
