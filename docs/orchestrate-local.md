# Local orchestration

The Go scheduler owns the specification, approval, task state and candidate. Use `engineering orchestrate PROJECT RUN` to inspect the next action. For Jira work, see the [Pstack workflow diagrams](maestro-fluxo-jira.md) and [implementation skill](../plugins/maestro/skills/implementar-card/references/fluxo.md).

| Action | Go behavior |
| --- | --- |
| `investigate` | Launches two read-only provider sessions and records their handoffs. |
| `implement` | Claims one approved task and runs its approved tests before and after the correction. |
| `review` | Launches an independent read-only session against the current candidate and records its handoff. |

Authorize provider calls before dispatch. Inspect incomplete attempts and confirm the worker stopped before recovery. See the [scheduler commands](local-first.md) for approval, evidence and recovery.
