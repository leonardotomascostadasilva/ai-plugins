# AI Plugins

Lean, composable agents and skills for software engineering with Claude Code. Start with one agent, load context on demand, delegate only when useful, and verify changes with real evidence.

## Quick start

Prerequisites: Git, Claude Code, and access to this private repository.

### Run locally (alternative)

Clone the plugin repository separately from the application you want to work on:

```sh
git clone https://github.com/leonardotomascostadasilva/ai-plugins.git
cd ai-plugins
git checkout main
PLUGIN_DIR="$(pwd)/plugins/engineering"
cd /path/to/your/application
claude --plugin-dir "$PLUGIN_DIR"
```

On Windows PowerShell, use:

```powershell
git clone https://github.com/leonardotomascostadasilva/ai-plugins.git
Set-Location ai-plugins
git checkout main
$PluginDir = Join-Path (Get-Location).Path 'plugins/engineering'
Set-Location C:/path/to/your/application
claude --plugin-dir "$PluginDir"
```

### Install from the marketplace

Inside Claude Code, run:

```text
/plugin marketplace add leonardotomascostadasilva/ai-plugins
/plugin install engineering@ai-plugins
```

Private repository access is required. Reload plugins or restart Claude Code if the commands are not yet visible. See [Claude Code plugin marketplaces](https://code.claude.com/docs/en/plugin-marketplaces) for installation and authentication details.

## Daily usage

Use one entry point for nontrivial engineering work:

```text
/engineering:engineering-mode Add distributed cache invalidation for merchant updates. Preserve existing API contracts and verify the behavior.
```

Claude chooses the relevant skill and delegates only when useful. For a small question or change, simply ask Claude directly.

### Typical flow

```mermaid
flowchart TD
    A[Engineer: goal and constraints] --> B[Engineering mode]
    B --> C[How: investigate]
    B --> D[Grill: resolve ambiguity]
    B --> E[Feature or debug]
    D --> E
    E --> F[Verify]
    F -->|Failure| E
    F -->|Evidence or blocker| G[Report]
    C --> G
    G --> H[Reflect when useful]
```

## Skills

| Command | Use when |
| --- | --- |
| `/engineering:engineering-mode <request>` | Let Claude choose the workflow. |
| `/engineering:how <question>` | Understand or critique existing code. |
| `/engineering:grill <goal>` | Clarify consequential requirements and acceptance criteria. |
| `/engineering:feature <goal>` | Plan and implement a scoped feature or refactor. |
| `/engineering:debug <symptom>` | Diagnose and fix a reproducible bug. |
| `/engineering:verify <change>` | Verify a change against acceptance criteria. |
| `/engineering:reflect <lesson>` | Propose a durable improvement to rules, skills or tools. |

### Examples

```text
/engineering:how How does the MongoDB outbox preserve ordering per merchant?
```

```text
/engineering:grill Design an atomic outbox claim with concurrent workers and expired-lock recovery.
```

```text
/engineering:feature Add outbox lock recovery. Preserve ordering and add integration tests.
```

```text
/engineering:debug Events are sometimes published twice. Reproduce and investigate before changing code.
```

```text
/engineering:verify Check the current diff for concurrency failures and run relevant tests.
```

```text
/engineering:reflect Avoid creating interfaces for single-use abstractions without a concrete benefit.
```

## Extended workflow (development stack)

To try these additions before merge, check out `docs/harness-guide` instead of `main` in the local installation instructions. After merge, use `main`.

| Command (prefix `/engineering:`) | Purpose |
| --- | --- |
| `create-verification-skill` | Bootstrap project-specific verification |
| `spec`, `plan`, `architect` | Agree on requirements, design and slices |
| `tdd`, `build-auto` | Execute approved work with checks |
| `checkpoint`, `resume`, `recall` | Preserve and recover relevant context |
| `simplify`, `gardening` | Reduce complexity and identify maintenance work |
| `ship` | Prepare an explicitly authorized delivery |
| `feedback`, `reflect`, `automate-me`, `constrain`, `triage` | Improve the harness using evidence |

For a substantial feature, use spec and plan, approve the plan, then invoke build-auto. Use ship separately when ready. Simple tasks should bypass unnecessary stages.

### Local checks

```sh
python scripts/validate.py
python -m unittest discover -s scripts -p "test_*.py"
claude plugin validate .
claude plugin validate ./plugins/engineering --strict
```

See [verification harness](docs/verification-harness.md), [risk policy](docs/risk-policy.md), [feedback](docs/feedback.md), [trust ladder](docs/trust-ladder.md) and [opt-in routines](docs/automation.md). Scripts require Python 3.10+. The verification runner executes reviewed commands only on explicit invocation; it is not a sandbox. No automatic transcript mining, hooks, scheduler or merge/deploy permissions are installed. Native Claude evaluations and token benchmarks remain pending.

## Agents

The native Claude session coordinates the work. There is no mandatory agent hierarchy.

| Agent | Responsibility |
| --- | --- |
| Explorer | Trace code and return source references. Read, Grep and Glob only. |
| Reviewer | Independently review correctness, regressions and complexity. |
| Verifier | Independently execute relevant local checks and report evidence. |

Use the agents indirectly through skills, or ask Claude explicitly to delegate a bounded task. Reviewer and Verifier have Bash access; review command permissions and use an isolated development environment. Their prompt restrictions are not a sandbox.

## Project context

Keep project-specific conventions in the target application's concise `CLAUDE.md`. Link to existing architecture docs, ADRs, domain terminology and test commands instead of copying everything into the prompt. Never store secrets in these files.

The plugin provides general engineering workflows; the application supplies its own architecture and acceptance criteria.

## Verification and autonomy

Feature and debug workflows request verification. Failed or unavailable checks must be reported, not treated as passing. Review changes and grant only necessary tool permissions. Commit, push, merge and deploy only with appropriate authorization.

Skills are instructions for the native agent loop, not a deterministic workflow engine. There are no mandatory hooks or automatic deployment steps in this version.

## Development

- [Engineering plugin](plugins/engineering/README.md)
- [Engineering principles](plugins/engineering/docs/principles.md)
- [Evaluation cases](plugins/engineering/evals/README.md)

Run the [validation guide](plugins/engineering/evals/README.md) before release. Runtime compatibility and token savings are not yet benchmarked. Compare against stock Claude Code using the same task, model and repository revision before claiming improvements.
