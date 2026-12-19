# Workflow

How the Maestro skills chain together, and where the optional Go utility observes them.

```mermaid
flowchart TB
    subgraph Skills["Skills (Claude Code / Codex)"]
        direction LR
        Setup["setup<br/>(once per repo)"] -.-> Refine
        Refine["refine<br/>grilling · domain-modeling<br/>wayfinder · to spec"] --> Tasks["tasks<br/>to-tickets"]
        Tasks --> Implement
        Diagnose["diagnose<br/>diagnosing-bugs"] --> Implement
        subgraph Implement["implement"]
            direction TB
            TDD["tdd: red → green<br/>(C#: csharp.md)"] --> Commit["commit"]
            Commit --> Review["review<br/>Standards ‖ Spec<br/>(two reviewers in parallel)"]
            Review --> Fixes["commit fixes on top"]
        end
        Implement --> Verify["verify: maestro check for ticket checks<br/>(else native /verify)"]
        Verify -->|pass| PR["pr<br/>Summary · Evidence · Merge Danger"]
        Verify -->|fail| Implement
    end

    subgraph Go["maestro (Go, optional, local observability)"]
        direction LR
        Hooks["maestro hook claude|codex<br/>SessionStart/End · SubagentStart/Stop"]
        Marks["maestro stage NAME<br/>maestro result pass|fail|blocked"]
        Log[("MAESTRO_LOG<br/>.jsonl")]
        Status["maestro status --watch<br/>(second terminal)"]
        Hooks --> Log
        Marks --> Log
        Log --> Status
    end

    Skills -. "plugin hooks<br/>(when MAESTRO_LOG is set and maestro is on PATH)" .-> Hooks
    Skills -. "flow marks each stage, review included" .-> Marks
```

## Skills

The skills do all the work. Implement follows Matt Pocock's `implement`: it works test-first, commits, runs the two-axis review on the session's commits and commits the fixes on top. Verification runs after that; a failure returns the work to implement, a pass goes to the pull request. Diagnose enters at implement with a red regression test.

Token-audit stands outside the flow: run it on its own in a consumer repository. Its script reports token-consumption findings deterministically, and fixes wait for approval.

## Go

The `maestro` utility observes the flow and trims command output; it never decides anything in the flow.

- The plugin hooks call `maestro hook` when a session or subagent starts and ends.
- Flow records stage marks with `maestro stage` and outcomes with `maestro result`.
- Everything lands in the JSONL file named by `MAESTRO_LOG`; `maestro status --watch` renders the stage timeline.
- For Claude, the log keeps each session's transcript path, and status reads the token usage from those transcripts to show tokens per row and per stage.
- `maestro run -- <command>` keeps a command's full output in a log and prints a short digest; implement, diagnose and verify use it when the binary is installed.
- `maestro check <ticket>` runs the ticket's approved `checks` block and prints one line when all pass or only the open checks; verify uses its exit code as the verdict for those criteria, and implement reruns a subset with `--only`.
- Review runs `maestro check docs/agents/standards.md` on the change before its reviewers: an open check is a hard violation of the rule its `id` names, and the Standards reviewer skips the rules a command settled.
- In Claude Code, a `PreToolUse` hook calls `maestro wrap`, which sends a single build or test command through `maestro run` even when the instructions are not followed; `MAESTRO_WRAP=0` turns it off.
- Without `MAESTRO_LOG`, the lifecycle hooks do nothing; without the binary, no hook does anything and the skills work the same.
