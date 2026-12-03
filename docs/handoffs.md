# Task handoff

Use the [scheduler CLI](local-first.md). Plan tasks in dependency order with id, scope, criteria and depends_on. The runtime tracks status, attempt and evidence; only one task per run can be active. Claim before delegation and record results against the matching task and attempt. Repair reopens affected dependents and clears candidate evidence. No automatic worker identity or process isolation is enforced.

The separate legacy handoff ledger format is retired. Keep actual native agent event references in evidence; do not invent them.
