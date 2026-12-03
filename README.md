# AI Plugins

One command for adaptive software engineering in Claude Code and Codex. The orchestrator invokes specialized skills and agents as needed, with concise context, evidence-driven verification and explicit approval boundaries.

## Local-first quickstart

A trusted platform-specific engineering executable and an authenticated Claude Code or Codex CLI are required. See [binary distribution](docs/distribution.md). Python remains necessary only for legacy optional tools and the transitional test suite. No remote repository, GitHub issue, PR, extra API key or server is needed for application work.

1. Open the application directory with the installed plugin (Claude) or project adapter (Codex).
2. Invoke engineering-mode with your goal. Refine requirements with the main session and explicitly approve the final specification. This approval covers the derived plan; material scope changes require new alignment.
3. The main session dispatches native agents sequentially and uses the local scheduler to persist the approved specification, task claims, attempts and evidence. Do not authorize unrelated or external actions.
4. Review the local changes and evidence. No automatic commit, push or merge.

Local files: `.engineering/runs/<name>/spec.md` and `state.json` (including plan and results), and optional compact `context.md`. Resume by invoking engineering-mode with the existing run name and asking to resume from its state. A running task requires confirmation that the old worker has stopped before recovery. A stale lock requires manual inspection; never delete an active lock.

The scheduler is a deterministic local state machine, not a native process launcher or security boundary. One task at a time per run; use one active run per project. Worktree isolation and parallel dispatch are not implemented. Candidate IDs and evidence are supplied by the orchestrator; initial Claude user feedback is positive; full traced provider acceptance remains incomplete. See [local CLI reference](docs/local-first.md).

## Experimental multi-agent team (Claude Code + Codex)

Clone the repository from `main`. Use a disposable target project first.

Claude Code: place the verified binary on PATH as engineering (engineering.exe on Windows), confirm engineering --version, then from the target project run `claude --plugin-dir /absolute/path/to/ai-plugins/plugins/engineering`, then `/engineering:engineering-mode <goal>`.

Codex: run `engineering install codex /absolute/path/to/ai-plugins /absolute/path/to/target` using the verified binary, then start Codex from the trusted target directory and invoke `$engineering-mode <goal>`. The installer refuses conflicting project config; review and merge the role configuration manually if needed. The Codex adapter has its own entrypoint and role prompts; the remaining Claude-specific skills are not automatically installed in Codex.

For implementation, both entrypoints select native agents by risk. Simple: alignment, implementer, independent verifier (including diff review). Medium: add planner/explorer when useful and separate reviewer. High: use all six roles and deep refinement. The main session asks material questions, coordinates dependencies and reports evidence. No external API client or permission bypass. Task state persists locally; native agent dispatch remains session-bound.

### Mandatory alignment

Every implementation request requires explicit human alignment in the main session; discovery and requirements delegation scale with risk. For consequential decisions, the orchestrator asks independent questions in rounds, recommends answers, and waits. Confirm the agreed scope, decisions and acceptance criteria before planning or code edits. If new material requirements emerge, reopen alignment. A clear task needs only a short confirmation; read-only requests bypass this gate. This is a model-level instruction, not a deterministic write guard.

### Cooperative records

For substantial work use [workflow records](docs/workflow-record.md) and [task handoffs](docs/handoffs.md). Validate with `python /path/to/ai-plugins/scripts/workflow.py record.json` and `python /path/to/ai-plugins/scripts/handoffs.py tasks.json`. These are optional local consistency checks, not enforcement hooks or a scheduler. The scripts require a local clone; marketplace installation does not guarantee the scripts are available.

### Smoke test

See [team-smoke](examples/team-smoke/README.md) for the deliberately failing fixture. Run local checks from the plugin repository:

```sh
python scripts/validate.py
python scripts/validate_components.py
python -m unittest discover -s scripts -p "test_*.py"
```

See [provider acceptance and benchmark protocol](docs/provider-acceptance.md). Live provider tests require installed, authenticated CLIs. A successful fixture repair alone does not prove delegation; inspect native agent events.

## Install

In Claude Code, inside your application repository:

```text
/plugin marketplace add leonardotomascostadasilva/ai-plugins
/plugin install engineering@ai-plugins
```

The marketplace is private; your GitHub credentials must have access. Reload plugins or restart Claude Code if needed. See [marketplace installation](https://code.claude.com/docs/en/plugin-marketplaces).

## Use one command

```text
/engineering:engineering-mode <describe your problem or goal>
```

You do not need to select individual skills. Engineering Mode uses Claude's native Skill tool to invoke the appropriate workflow, and delegates to specialist agents only when useful. It continues in the same conversation after any required approvals.

### Examples

```text
/engineering:engineering-mode Explain how our MongoDB outbox preserves ordering.

/engineering:engineering-mode Fix duplicate event publication; reproduce the bug and verify the fix.

/engineering:engineering-mode Implement Redis backplane invalidation across five API instances. Preserve API contracts and test failure paths.

/engineering:engineering-mode Review the current diff for concurrency bugs and unnecessary abstractions.

/engineering:engineering-mode Resume the approved plan from .engineering/checkpoints/outbox.md.

/engineering:engineering-mode Set up project-specific verification for this API.

/engineering:engineering-mode Prepare a pull request for the verified changes.
```

| Problem | Typical routing |
| --- | --- |
| Understand code | How, Explorer if needed |
| Bug or feature | Risk-adaptive pipeline with human alignment; use Debug, TDD, Spec, Architect or Plan as supporting skills when needed |
| Review | Verify and independent Reviewer when useful |
| Maintenance | Triage or Gardening |
| Improve the harness | Reflect, Automate Me or Constrain |
| Delivery | Ship, only if explicitly requested |

Human alignment and independent verification are required; agent count scales with risk. Approve the refined specification once, then continue autonomously within that scope. New material risks, missing evidence or scope changes may require another decision. No automatic merge, deployment or production access.

## Model routing

Claude: start with `claude --model opus` or select `/model opus` for the chief session. Native subagent defaults: explorer/verifier Haiku, requirements Opus, planner/implementer/reviewer Sonnet. High-risk review may request Opus and complex verification Sonnet. Check actual model names in native agent events; account policies may override defaults. Codex uses the selected model with low/medium/high role-specific reasoning effort; no fixed model IDs. Neither provider uses an extra API client.

Reuse compact discovery references from context.md rather than repeating broad searches. Independent reviewer/verifier must inspect the current diff and execute actual checks. No measured token savings yet.

## Update

```text
/plugin marketplace update ai-plugins
/plugin update engineering@ai-plugins
```

## Run from a local clone

macOS/Linux:

```sh
git clone https://github.com/leonardotomascostadasilva/ai-plugins.git
cd ai-plugins
PLUGIN_DIR="$(pwd)/plugins/engineering"
cd /path/to/application
claude --plugin-dir "$PLUGIN_DIR"
```

Windows PowerShell:

```powershell
git clone https://github.com/leonardotomascostadasilva/ai-plugins.git
Set-Location ai-plugins
$PluginDir = Join-Path (Get-Location).Path 'plugins/engineering'
Set-Location C:/path/to/application
claude --plugin-dir "$PluginDir"
```

## Components

The main session coordinates; Explorer, Requirements, Planner, Implementer, Reviewer and Verifier are specialist subagents. Individual skills remain available as `/engineering:<name>` for optional direct use. See [skills directory](plugins/engineering/skills/) and [agents directory](plugins/engineering/agents/).

Keep application-specific knowledge in a concise CLAUDE.md and linked project documentation. Use project-local verification, checkpoints and feedback only when useful.

## Component authoring

See the [responsibility audit](docs/responsibility-audit.md). Claude agent bodies are canonical; CI rejects Codex instruction drift. For optional local bounded command execution see [worker loop](docs/worker-loop.md).

Use the [minimal templates](templates/) and [component design policy](docs/component-design.md). Add roles only for a distinct responsibility, permissions, context or independent judgment; reuse existing skills first. The validator checks size budgets and provider role parity; behavioral quality needs evals.

## Validation and development

```sh
python scripts/validate.py
python -m unittest discover -s scripts -p "test_*.py"
claude plugin validate .
claude plugin validate ./plugins/engineering --strict
```

Python 3.11+ is required to run the complete local test suite. See [native evals](plugins/engineering/evals/README.md), [verification harness](docs/verification-harness.md), [risk policy](docs/risk-policy.md), [feedback](docs/feedback.md), [trust ladder](docs/trust-ladder.md), [opt-in routines](docs/automation.md) and [principles](plugins/engineering/docs/principles.md).

This is model-driven orchestration, not a deterministic workflow engine. Tool permissions and approval prompts still apply. The optional runner is not a sandbox. Runtime routing and token savings have not yet been benchmarked.
