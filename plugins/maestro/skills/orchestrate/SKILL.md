---
name: orchestrate
description: Coordinate approved multi-task local engineering runs with durable state, bounded dispatch inspection and evidence-backed handoffs.
disable-model-invocation: true
---

# Local orchestrate

Read the native provider bridge. For a substantial approved run, reuse the existing engineering scheduler; never create a competing state file or claim multiple writers. Read docs/local-first.md or command help from the trusted runtime repository.

Use engineering orchestrate PROJECT RUN to inspect the next action. It is read-only, not a claim or worker launch. Claim one ready task using engineering run PROJECT RUN claim, obtain its compact context, delegate to a real native agent if available, and independently verify the result before recording evidence. Read-only independent investigations may run concurrently; implementation remains single-writer.

For explicitly approved subprocess execution use the existing autopilot with its exact approved configuration, timeout and token budget. Do not run it alongside a native writer. Stop on stale approval, unknown usage, blocked state or an active attempt whose worker termination is unconfirmed. Never clear locks blindly. Finish with candidate fingerprint, review and verification; no implicit publication or merge.
