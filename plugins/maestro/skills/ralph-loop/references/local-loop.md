# Local loop contract

Adapted from Cursor Ralph Loop at 74dd2291e8e37b12fd6dc49b2acbd655c6bdaf12; see ../LICENSE.

- One writer, one approved run. Maximum three attempts per task; no unlimited mode.
- The existing autopilot executes independent checks and records observed provider tokens. Budget is checked between calls, not a hard provider-side token cap; an individual invocation can exceed it.
- Stop for stale approval, exhausted attempts or budget, uncertain usage, changed protected files, timeout, cancellation or nonretryable provider failure.
- Ctrl-C in the owning terminal requests context cancellation. It is not proof that every descendant process has exited. Inspect actual process state before recovery; never remove locks or state to bypass recovery.
- Preserve all attempt evidence. Completed tasks are not replayed; interrupted attempts require explicit recovery. Do not overwrite the approved configuration or reset usage.
- No stop hook, indefinite recurrence, completion-promise tag or automatic publication.
