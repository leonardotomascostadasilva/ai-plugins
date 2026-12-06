---
name: continual-learning
description: Review incremental workspace transcript changes for durable preferences and facts, then apply approved memory updates.
disable-model-invocation: true
---

# Continual learning

Read the native provider bridge and references/memory-updater.md. Use only explicitly supplied workspace transcripts or provider-exposed workspace session artifacts. No global transcript scanning.

Delegate the updater reference to one native read-only agent if available; otherwise disclose the limitation and perform the review in the current session. Do not simulate a subagent.

Return a concise proposed patch and source identities. Apply only after user approval and after checking that AGENTS.md and the reviewed sources have not changed. Never replace existing unrelated instructions. Record processed identities only after a completed approved review, including an approved no-change review. Do not run a model call from a stop hook or schedule unattended learning.

If no high-signal changes exist, report "No high-signal memory updates." See the updater reference for the index contract and limits.
