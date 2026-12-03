# Cooperative workflow record

Use the [local scheduler](local-first.md) as the single source of truth: spec.md and state.json contain approval, ordered tasks, candidate and evidence. A changed specification invalidates approval. Registering a candidate or repairing a task invalidates previous review and verification. The runtime validates current state, transitions and candidate fingerprints; it does not authenticate the human or independently prove execution.

The legacy standalone scope-hash record and history validator are retired. Their separate JSON format is not migrated automatically. Preserve historical records as needed; begin a new approved run for new work. The scheduler is not a tamper-proof history or sandbox.
