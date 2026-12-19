# Workflow

How the maestro agent, the skills and their scripts fit together.

```mermaid
flowchart TB
    User(["you: approvals"]) <--> Agent
    subgraph Agent["maestro agent (main thread: claude --agent maestro:maestro)"]
        direction LR
        Setup["setup<br/>(once, run by you)"] -.-> Refine
        Refine["refine<br/>grilling · domain-modeling<br/>wayfinder · to spec"] --> Tasks["tasks<br/>tickets + checks"]
        Tasks --> Implement
        Diagnose["diagnose"] --> Implement
        subgraph Implement["implement"]
            direction TB
            TDD["tdd: red → green"] --> Commit["commit"]
            Commit --> Review["review<br/>Standards ‖ Spec<br/>(reviewer agents)"]
            Review --> Fixes["commit fixes on top"]
        end
        Implement --> Verify["verify<br/>check.sh, then manual criteria"]
        Verify -->|pass| PR["pr"]
        Verify -->|fail| Implement
    end
    Guard["hook: guard.sh<br/>no commit or push on the default branch"] -. "every Bash call" .-> Agent
```

## Agent

`agents/maestro.md` holds only the routing: which skill handles which request, when to stop, and what to carry between stages. It runs as the main thread so it can ask for approvals; a subagent could not. It invokes each stage skill with the Skill tool, and review starts the read-only `reviewer` agent for each axis. In Codex, which has no plugin agents, you call the stages yourself.

## Skills

The skills do all the work. Implement works test-first, commits, runs the two-axis review on the session's commits and commits the fixes on top. Verification runs after that; a failure returns the work to implement, a pass goes to the pull request. Diagnose enters at implement with a red regression test. Setup and token-audit stand outside the workflow: you run them yourself.

The skills find the repository's configuration in `docs/agents/`: refine, tasks and review read `issue-tracker.md` (tasks and refine also `triage-labels.md`), implement and diagnose follow `domain.md` to the glossary and ADRs, and review cites the rules in `standards.md`.

## Scripts

- `verify/scripts/check.sh <file>` runs a ticket's approved `checks` block and prints one line when all pass, or only the open checks; verify uses its exit code as the verdict for those criteria (for tickets without checks the agent prefers the harness's own `/verify`), and implement reruns a subset with `--only`. Review runs it on `docs/agents/standards.md`: an open check is a hard violation of the rule its `id` names, and the Standards reviewer skips the rules a command settled.
- `verify/scripts/run.sh <command>` keeps a command's full output in a log and prints a short digest; implement, diagnose and verify run builds and suites through it.
- `hooks/guard.sh` refuses commits and pushes on the default branch and `--no-verify`, before the command runs.
- `token-audit/scripts/audit.sh` reports token-consumption findings, read-only and deterministic.
