---
name: build-auto
description: Execute an approved implementation plan with verification between slices.
disable-model-invocation: true
---

Require an approved plan. Execute ready vertical slices in dependency order; use engineering:tdd where practical and engineering:verify after each. Record evidence and checkpoint progress. Retry evidenced failures at most twice per slice; stop on blockers, scope changes or consequential contract, data, security or external actions pending approval. Review the final diff. No commit, push, merge or deploy without explicit authorization.
