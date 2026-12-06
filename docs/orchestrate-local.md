# Local orchestration

Inspired by upstream Orchestrate, without Cursor cloud SDK or Slack. The existing scheduler is the sole state owner.

engineering orchestrate PROJECT RUN returns a bounded ready list (32 IDs), full ready count, active task/attempt and next action. It makes no claims or writes and launches no processes. Revalidate state at the claim boundary.

Handoff: task ID, attempt, approved spec hash, changed paths, evidence pointers and unresolved blockers. Use existing context and run commands. Independently run approved checks; never accept a worker self-report as proof. Persist evidence before recording completion. Recover only after confirming the old writer stopped.

Independent read-only native agents may work concurrently. Multiple implementation worktrees, deterministic patch reconciliation, conflict recovery and aggregate parallel budget accounting are not implemented. Do not describe this as full upstream parity. Tests and provider acceptance remain required.
