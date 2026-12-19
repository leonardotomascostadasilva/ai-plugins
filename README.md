# Maestro

Maestro is an engineering workflow for Claude Code and Codex, packaged as a plugin with three parts: **skills** (one per stage), **agents** (the `maestro` coordinator and a read-only `reviewer`) and **hooks** (one guard). It turns approved requirements into small changes, verifies them against observable behavior, and sends each change through independent review before opening a pull request. It needs nothing installed beyond the plugin and writes nothing to your `CLAUDE.md` or `AGENTS.md`.

## Workflow

```mermaid
flowchart LR
    Setup -.-> Refine
    Refine --> Tasks --> Implement
    Diagnose --> Implement
    Implement --> Review["Review: standards + spec"]
    Review -->|fixes committed| Verify
    Verify -->|pass| PR["Pull request"]
    Verify -->|fail| Implement
```

See [the workflow doc](docs/workflow.md) for how the agent, the skills and the scripts fit together.

## Install

Use an up-to-date, authenticated Claude Code or Codex CLI. Clone this repository and run the matching pair of commands from its root.

**Claude Code**

```sh
claude plugin marketplace add .
claude plugin install maestro@maestro-workflow
```

**Codex**

```sh
codex plugin marketplace add .
codex plugin add maestro@maestro-workflow
```

## Quick start

In the repository you work on, run `/maestro:setup` once. It records the issue tracker, domain docs, coding standards and guard rails under `docs/agents/`, and can set the maestro agent as the default for the repository.

Then start Claude Code as the coordinator and describe the work:

```sh
claude --agent maestro:maestro
```

```text
Fix the worker CLI so --retry 0 exits 2 with a clear error. Preserve positive
intervals. Verify both cases, get independent review and open a PR.
```

The agent runs as the main thread, so it can stop for your approvals: the specification, the tickets and their checks, and each pull request. It invokes one skill per stage: a clear approved fix starts at implement, a larger feature goes through refine and tasks first. Ask for "refinement only" to stop at the specification, or "validate these changes" to verify and review without editing. Setting `"agent": "maestro:maestro"` in the repository's `.claude/settings.json` makes it the default for every session there; setup offers that.

In Codex, which has no plugin agents, call the stages yourself from `/skills`. Codex does not fill in `${CLAUDE_SKILL_DIR}`, which the skills use for their scripts: it means the folder of the skill that names it.

### Stages

| Stage | Skill | What it does |
| --- | --- | --- |
| Setup | `/maestro:setup` | Once per repository. Writes `docs/agents/` (issue tracker, triage labels, domain docs, numbered coding standards with their checks), moves ADRs into `docs/adr/` and proposes the guard rails. It leaves `CLAUDE.md` and `AGENTS.md` alone. |
| Refine | `refine` | Picks grilling, grilling with docs (glossary and ADRs), wayfinder (a multi-session decision map) or to spec, and publishes the approved specification as an issue. |
| Tasks | `tasks` | Slices the specification into tracer-bullet tickets with blocking links and a `checks` block each, and records your approval of the checks. |
| Diagnose | `diagnose` | Builds a red feedback loop, minimises it, ranks hypotheses, instruments, and lands a regression test with the fix. |
| Implement | `implement` | Agrees the test seams with you, works red → green, commits, runs review on the session's commits and commits the fixes on top. C# tests follow the bundled conventions unless the repository has its own. |
| Verify | `verify` | Runs the ticket's checks, then the criteria only a person or the application can show, with evidence for each. |
| Review | `review` | Runs a Standards reviewer and a Spec reviewer in parallel fresh contexts and reports both axes side by side. |
| Pull request | `pr` | Writes the body (summary, the smallest useful diagram, before and after evidence, merge danger) and opens it when authorized. Never merges. |
| Token audit | `/maestro:token-audit` | Standalone. A read-only script reports what costs tokens in the repository; fixes wait for approval. |

The reviewer runs on Sonnet at medium effort, stops after 40 turns and starts without the repository's `CLAUDE.md` files (`omitClaudeMd`), since its packet names the standards sources it needs. Change `model`, `effort` or `maxTurns` in `agents/reviewer.md` to trade cost for depth.

## Deterministic checks

Verification spends the fewest tokens when a program, not the model, gives the verdict. Following the loop of Anthropic's [Rattle](https://github.com/anthropics/rattle) (a contract, a checker that names each open goal, and done meaning exit 0), Tasks writes every criterion a command can observe as a check:

```checks
id: retry-zero
run: ./worker --retry 0
exit: 2
contains: retry interval must be positive
```

The verify skill's `scripts/check.sh` runs the `checks` blocks of a Markdown file from the top of the working tree, each in its own process group, so a timeout or a check that leaves something running stops it all. When all pass it prints one line; otherwise each open check's reason, command, log path and at most 30 lines of digest. Exit codes: 0 all pass, 1 some open, 2 a wrong call or file, 3 not approved. `--only <id-prefix>` reruns a subset while implementing.

`check.sh --approve <file>` records, after you approve the tickets, a hash of what the checks demand (ids, commands, exit codes, texts and timeouts; not layout or prose) in the repository's common git directory, shared by its worktrees. A check edited to pass withholds the verdict instead of passing. Criteria only a person can judge stay in prose, marked *(manual)*.

The same mechanism enforces coding standards: each rule a command can decide gets a check in `docs/agents/standards.md`, with an `id` made of the rule's ID and a name (`x1-no-secrets`). Review runs them on the change before its reviewers, with the starting commit in `$MAESTRO_BASE`, the diff in `$MAESTRO_DIFF` and the changed paths in `$MAESTRO_CHANGED`; an open check is a hard violation, and the Standards reviewer skips the rules a command settled. Setup also has tested mutation-testing recipes (gremlins, cargo-mutants, mutmut) that decide whether new tests catch a broken change.

## Context efficiency

Builds and test suites run through the verify skill's `scripts/run.sh`. It keeps the full output in a log in the git directory, prints only the summary on success, or the failing lines with five lines of context, the summary and the last 15 lines on failure, and returns the command's exit code. The newest 50 logs are kept. On the benchmark below it keeps 72–94% of the test output out of the context.

Implementation and review run in separate contexts, and each reviewer receives only its packet: one diff file in the git directory, its axis brief, and the specification or the standards sources. Between stages the agent passes only the ticket, failed checks, unmet criteria, blockers and evidence paths. For usage, use the native `/usage`, `/doctor` and OpenTelemetry metrics in Claude Code, and `/status` in Codex.

## Guard rails

In Claude Code, the plugin's `PreToolUse` hook refuses `git commit` and `git push` while the default branch (origin's `HEAD`, `main` or `master`) is checked out, a push that targets it, and `--no-verify`. The agent gets the reason and creates a branch instead. Set `MAESTRO_GUARD=0` before starting Claude to turn it off; a command the agent runs cannot. The hook reads the command's text, so it is a guard against mistakes, not a security boundary.

Setup adds the layers that hold for people, Codex and CI as well: a `pre-commit` hook in `.githooks/` that refuses commits on the default branch, staged local secret files (`.env`, `appsettings.*.Local.json`, `secrets.json`) and secrets that gitleaks finds; `.gitignore` entries for those files; `permissions.deny` rules in `.claude/settings.json`; and, with your approval, a GitHub ruleset or GitLab protected branch.

## Layout

```text
plugins/maestro/
├── agents/   maestro.md (coordinator), reviewer.md (read-only, Sonnet)
├── skills/   setup, refine, tasks, diagnose, implement, verify, review, pr, token-audit
│             verify/scripts/: check.sh, checks.awk, run.sh, digest.awk
└── hooks/    hooks.json, guard.sh
```

Scripts are POSIX `sh` and `awk`, except `check.sh`, which uses bash for process groups. Maestro's refine, tasks, implement, diagnose, review, pr and setup instructions are copied from [Matt Pocock's skills](https://github.com/mattpocock/skills) (MIT, see `plugins/maestro/LICENSE-mattpocock-skills`), with cross-references adapted, the TypeScript test examples rewritten in C#, and setup extended with coding standards and guard rails. The plugin packaging was informed by [Cursor's plugins](https://github.com/cursor/plugins) and [Lauren Tan's plugins](https://github.com/poteto/plugins).

## Upgrading from 1.x

- `/maestro:flow` is now the maestro agent: start it with `claude --agent maestro:maestro`.
- The Go utility is gone: remove the `maestro` binary and `MAESTRO_LOG`. Checks and output digests come from the verify skill's scripts.
- Approve each ticket's and `docs/agents/standards.md`'s checks again (`check.sh --approve`): 2.0 records approvals in a new form, so 1.x approvals give exit 3.
- Setup no longer writes `AGENTS.md` or `CLAUDE.md`. If a 1.x setup put a `## Coding standards` section in `AGENTS.md`, move its rules into `docs/agents/standards.md`, or leave them: review still reads that section.

## Development

```sh
python3 -B -m unittest discover -s tests
bash scripts/token-bench.sh
```

The tests check the plugin layout, the agent and skill frontmatter, the guard hook's scenarios, `check.sh` (parsing, a seeded round trip, approvals, verdicts and process cleanup) and `run.sh`, without model calls. `token-bench.sh` (needs pytest) measures how much test output `run.sh` keeps out of the context on a throwaway project with a failing suite. `AGENTS.md` lists the full verification.
