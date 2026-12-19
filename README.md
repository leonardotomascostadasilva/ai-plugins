# Maestro

Maestro is a skills-first engineering workflow for Claude Code and Codex. It turns approved requirements into small changes, verifies them against observable behavior, and sends each change through independent review before opening a pull request.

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

See [the workflow doc](docs/workflow.md) for each stage's skills and where the Go utility observes them.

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

Start a new session in the consumer repository. Claude Code lists the Maestro commands in its slash menu. Codex lists installed skills in `/skills`. Use the picker to insert the corresponding skill.

**Optional Go utility**

```sh
go install ./cmd/maestro
```

Put Go's binary output directory on `PATH`. The skills work independently of the utility.

## Quick start

Start with `/maestro:flow` in Claude Code or select Maestro’s **flow** from `/skills` in Codex. For example:

```text
/maestro:flow Fix the worker CLI so --retry 0 exits 2 with a clear error.
Preserve positive intervals. Verify both cases, get independent review and open a PR.
```

Flow reads the packaged instructions for each selected stage on demand. A clear approved fix starts at implementation. A larger feature goes through refinement as needed and task planning. Ask for “refinement only” to stop at the specification, or “validate these changes” to run verification and review without editing or publishing. Missing approvals or an unavailable independent reviewer pause delivery.

### Run individual stages

Suppose a worker CLI needs to reject a zero retry interval with a nonzero exit and a useful error.

| Step | Claude Code | Codex | Input and result |
| --- | --- | --- | --- |
| Setup | `/maestro:setup` | Pick **setup** | Run once per consumer repository. Confirm the issue tracker, domain docs and coding standards; Setup writes `docs/agents/`, an `AGENTS.md` with the Maestro block and a numbered `## Coding standards` section, a `CLAUDE.md` that only imports it, and moves ADRs into `docs/adr/`. |
| Refine | `/maestro:refine` | Pick **refine** in `/skills` | Describe the retry behavior. Refine picks grilling, grilling with docs (grilling plus domain modeling: glossary and ADRs), wayfinder (multi-session decision map, with research and prototype tickets) or to spec (synthesize an already settled conversation). Interviews end in to spec: approve the specification and criteria, and it is published as an issue; Refine then offers Tasks to break that issue into sub-issues. |
| Tasks | `/maestro:tasks` | Pick **tasks** | Pass the approved specification. Approve the tracer-bullet breakdown and each ticket's `checks`, then Tasks publishes one card per ticket with blocking links and records the approval with `maestro check --approve`. Choose a task with a public CLI check. |
| Diagnose | `/maestro:diagnose` | Pick **diagnose** | Report the bug or regression. Diagnose builds a red feedback loop, minimises it, ranks hypotheses, instruments, and lands a regression test with the fix. |
| Implement | `/maestro:implement` | Pick **implement** | Pass the approved task. Implement agrees the test seams with you and works red → green; C# tests follow the bundled conventions unless your repository defines its own. It commits, runs Review on the session's commits and commits the fixes on top. |
| Verify | `/verify` | Pick **verify** | Supply the criteria. Run the executable with zero and a valid interval, and capture exit codes and output. |
| Review | `/maestro:review` | Pick **review** | Name the fixed point, usually the base branch. Review runs a Standards reviewer and a Spec reviewer in parallel fresh contexts (`maestro:reviewer` in Claude, fresh sessions in Codex) and reports both axes side by side. |
| Pull request | `/maestro:pr` | Pick **pr** | Writes the body: summary with the smallest useful diagram, before and after evidence, and merge danger. Leave merging to the maintainer. |

Each reviewer receives only its packet: one diff file written inside the git directory, its axis brief, and the specification or the standards sources plus the path of a code-smell baseline, which the reviewer reads itself. Reviewers read other files only to confirm or rule out a finding. In Claude the reviewer runs on Sonnet at medium effort, stops after 40 turns and starts without the repository's `CLAUDE.md` files (`omitClaudeMd`), since its packet names the standards sources it needs; change `model`, `effort` or `maxTurns` in `agents/reviewer.md` to trade cost for depth. After a failed verify, review covers only the commits since the last review and checks the earlier findings. Implement commits fixes for the findings on top and then hands off to verification; verification failures return the work to implementation. Report a blocker when another cycle cannot make progress.

## Guard rails

In Claude Code, the plugin's `PreToolUse` hook refuses `git commit` and `git push` while the default branch (origin's `HEAD`, `main` or `master`) is checked out, a push that targets it, and `--no-verify`. The agent gets the reason and creates a branch instead. It needs no setup and no Go utility. Set `MAESTRO_GUARD=0` before starting Claude to turn it off; a command the agent runs cannot. The hook reads the command's text, so it is a guard against mistakes, not a security boundary.

Setup adds the layers that hold for people, Codex and CI as well. Each is native to its tool: a `pre-commit` hook in `.githooks/` that refuses commits on the default branch, staged local secret files (`.env`, `appsettings.*.Local.json`, `secrets.json`) and secrets that gitleaks finds in the staged lines; `.gitignore` entries for those files; `permissions.deny` rules in `.claude/settings.json` so Claude doesn't read or edit them; and, with your approval, a GitHub ruleset or GitLab protected branch so the default branch changes only through pull requests. `appsettings.json` stays in git and holds only safe configuration; secrets go to user-secrets or the environment.

## Observability

Use the native agent panels or switch between agents in the harness. Claude Code exposes session usage through `/usage` and token categories through its optional OpenTelemetry metrics. For Codex, use `/status` for the current session and inspect the `turn.completed.usage` events from `codex exec --json` for completed noninteractive turns. Codex also exposes optional per-attempt usage and agent IDs in its native `PostModelRequest` hook. Compare equivalent scopes and keep provider totals separate from subagent figures. [Claude monitoring](https://code.claude.com/docs/en/monitoring-usage) · [Codex JSON events](https://learn.chatgpt.com/docs/non-interactive-mode#make-output-machine-readable) · [Codex model-request hooks](https://learn.chatgpt.com/docs/hooks#premodelrequest-and-postmodelrequest)

For a local lifecycle timeline, set an absolute log path before starting the provider. Use a fresh log for each workflow. Flow marks each stage with `maestro stage <name>` and records verify and review outcomes with `maestro result`, so one session shows its stages as they change. `MAESTRO_STAGE` still labels a whole session when you run stages separately. In Codex, review and trust the plugin hook definitions through `/hooks` where required.

```sh
mkdir -p .maestro
export MAESTRO_LOG="$PWD/.maestro/worker-retries.jsonl"
claude
# In a second terminal, set the same MAESTRO_LOG and run:
maestro status --watch
```

Illustrative view from another terminal while the session is open:

```text
MAESTRO

PROVIDER  SESSION  AGENT  NAME      STAGE      MODEL              ELAPSED  IN      CACHED  OUT    LIFECYCLE
claude    s1       --     session   --         claude-opus-5-5    6m10s    61.2k   2.4M    18.3k  open
claude    s1       a1     Explore   implement  claude-opus-5-5    12s      14.0k   41.5k   1.2k   ended
claude    s1       a2     reviewer  review     claude-sonnet-5-5  40s      22.7k   96.0k   2.9k   open

Observed wall-clock span: 6m10s
Observed tokens (in, cached, out): 97.9k, 2.5M, 22.4k

STAGES

STAGE      ELAPSED  IN      CACHED  OUT    RESULT  SUMMARY
refine     2m3s     18.4k   610.2k  6.1k   --      --
implement  1m30s    30.1k   702.8k  5.9k   --      --
verify     25s      6.2k    280.4k  1.1k   fail    2 acceptance checks failing
implement  1m2s     12.5k   395.0k  2.6k   --      --
verify     30s      5.0k    301.7k  1.0k   pass    --
review     40s      25.7k   247.4k  5.7k   --      --

Current stage: review
```

`open` means a start was observed without an end. Aborted sessions or missing hooks can leave open rows, and resumed sessions with the same ID share a row within a log. When the provider signals a resume, elapsed time restarts at that resume. The wall-clock span includes gaps and overlaps. A row without its own stage label takes the stage marked when it started. `--watch` redraws every two seconds until interrupted. Stage results apply to the latest marked stage, the last one wins, and summaries are the agent's own single line capped at 120 characters; the handoff and PR evidence remain the source of truth. Lifecycle events do not establish success or provide tool counts or retries. Consult native usage and diagnostics for those signals. The local log contains provider, timestamps, IDs, names, available model and stage labels, stage result summaries and, for Claude, the local transcript path from the hook.

Token columns come from Claude Code's own transcripts, read by `maestro status` each time it renders; Codex rows show `--`. `IN` is uncached input plus cache writes, `CACHED` is cache reads, which are billed at a fraction of input, and `OUT` is output, thinking included. A response written as several transcript lines counts once. A session row counts only its own responses and each subagent row counts its own transcript. When transcripts overlap, as after `/clear`, a response counts once, in the first row that shows it, so rows add up without double counting. Stage totals assign each response to the stage marked most recently before it, whichever row it came from; responses before the first mark belong to no stage, so stage totals can be smaller than the overall total. The MODEL column falls back to the transcript's model when the hook gives none. Only usage fields are read; prompts and replies never enter the log. Treat the figures as local estimates and reconcile with `/usage` or OpenTelemetry for billing. Lifecycle events never carry outcome or summary fields. Logs with stage marks need this version of `maestro status`.

## Context efficiency and customization

Keep implementation and review in separate contexts. Pass concise results, failed checks, unmet criteria, blockers and evidence paths. Retrieve original logs when needed. Prefer targeted commands and structured test output, preserving actionable diagnostics. Claude supports structured output replacement for covered tools. Codex supports blocking feedback on covered paths, with limitations on structured replacement. Maestro uses compact handoffs. With the Go utility installed, implement, diagnose and verify run builds, suites and feedback loops through `maestro run -- <command>`, which saves the full output to a log in the git directory (`MAESTRO_RUN_DIR` overrides it), prints only the summary on success or the failing lines with five lines of context, the summary and the last 15 lines on failure, and returns the command's exit code (126 when not executable, 127 when missing, 128 plus the signal when killed). The log path is printed, so nothing is lost, and the newest 50 logs are kept. Wrap pipes or `&&` chains in `sh -c '…'`. In Claude Code the plugin also applies this without relying on the instructions: a `PreToolUse` hook runs `maestro wrap`, which rewrites a single build or test command (such as `go test`, `go vet`, `pytest`, `npm test`, `jest`, `tsc`, `dotnet test`, `cargo test`, `make` or `gradle`; see `cmd/maestro/wrap.go` for the full list) to `maestro run -- <command>`. Commands with pipes, redirects, `;` or `&`, background runs, `--watch` or `--pdb` runs and every other command run unchanged; set `MAESTRO_WRAP=0` to turn the rewrite off. Claude Code checks permission rules against the rewritten command, so an allow rule such as `Bash(go test *)` needs a matching `Bash(maestro run -- go test *)`. [Claude PreToolUse](https://code.claude.com/docs/en/hooks#pretooluse) · [Claude PostToolUse](https://code.claude.com/docs/en/hooks#posttooluse) · [Codex hooks](https://learn.chatgpt.com/docs/hooks#posttooluse)

To find what costs tokens in a consumer repository, run `/maestro:token-audit` in Claude Code or pick **token-audit** in Codex. It stands outside flow. A read-only script checks, deterministically, the size of always-loaded instructions (root files, unscoped `.claude/rules` and up to five levels of `@imports`) and of nested `CLAUDE.md` or `AGENTS.md` files, committed generated or large text files that diffs show in full (skipped until the first commit), build output whose artifacts are committed, that git does not ignore or that Read can still open, missing or verbose test commands, and configured MCP servers. The agent reports the findings by severity, applies fixes only after approval and reruns the script to show which cleared. In Claude Code it ends by suggesting the native `/doctor` checkup, which weighs installed skills, plugins and MCP servers by their measured context cost, something a script cannot see. Pair it with the token columns of `maestro status` to see the effect.

Edit `AGENTS.md` for shared repository guidance, the relevant `SKILL.md` for one stage, or the reviewer definition for review behavior. Keep language and framework rules in the consumer repository; the bundled C# test conventions apply only where it defines none. The workflow and approvals live in the harness. Go reads local lifecycle metadata and trims command output, and corrections are made manually in Markdown or encoded in deterministic checks.

Maestro's refine, tasks, implement, diagnose, review, pr and setup instructions are copied from [Matt Pocock's skills](https://github.com/mattpocock/skills) (MIT, see `plugins/maestro/LICENSE-mattpocock-skills`), with cross-references adapted, the TypeScript test examples rewritten in C#, and setup extended to scaffold the `AGENTS.md` layout and coding standards that review cites. The plugin packaging and focused skill layout were informed by [Cursor's plugins](https://github.com/cursor/plugins) and [Lauren Tan's plugins](https://github.com/poteto/plugins).

### Deterministic acceptance checks

Verification spends the fewest tokens when a program, not the model, gives the verdict. Following the loop of Anthropic's [Rattle](https://github.com/anthropics/rattle) (a contract, a checker that names each open goal, and done meaning exit 0), Tasks writes every criterion a command can observe as a check in a `checks` block of its ticket:

```checks
id: retry-zero
run: ./worker --retry 0
exit: 2
contains: retry interval must be positive
```

`maestro check <file>` reads the `checks` blocks of a Markdown file (or a whole plain file), runs each `run` through `sh -c` from the top of the working tree, in file order, stops whatever a check leaves running (on Unix; on Windows only the shell), and keeps each output in a log of its own under `maestro run`'s log directory. When all pass it prints one line. Otherwise it prints each open check's id, the reason (exit code, missing or unwanted text, timeout), the command, the log path and at most 30 lines of digest, so the agent works only on what is open. Exit codes: 0 all pass, 1 some open, 2 a wrong call or file, 3 not approved. `--only <id-prefix>` reruns a subset while implementing.

`maestro check --approve <file>` records, after the user approves the tickets, a fingerprint of what the checks demand (ids, commands, exit codes, texts and timeouts; not layout or prose) in the repository's common git directory, shared by its worktrees. Check gives no verdict on checks whose fingerprint was never approved, so a check edited to pass withholds the verdict instead of passing. The approval itself rests on the skills: they run `--approve` only after the user approves, as Rattle's own skill says never to get a pass by weakening a contract. Expectations match the whole output without colour codes; leading and trailing spaces in a value are ignored, and an empty `contains` or `absent` is an error. Flow sends a ticket with checks to Maestro's verify rather than the native `/verify`. Criteria only a person can judge stay in prose, marked *(manual)*, and verify handles them as before.

The same mechanism enforces coding standards. Setup adds a check to `docs/agents/standards.md` for each numbered rule a command can decide, with an `id` made of the rule's ID, a hyphen and a name (`x1-no-secrets` for X1), and the user approves them. A check that covers only part of a rule is named `x1-partial-…`: it reports violations, but the reviewer still judges the rule. Review runs them before starting its sub-agents, with the starting commit in `$MAESTRO_BASE`, the change's diff in `$MAESTRO_DIFF` and the changed paths in `$MAESTRO_CHANGED`, so they judge only what the change adds, across the whole change even in a follow-up review. An open check is a hard violation of its rule. The Standards reviewer is told which rules a command settled and skips them, so its tokens go to what only a reader can judge. The same file can hold a mutation-testing check on the change, which decides whether the new tests actually catch a broken change; setup has tested recipes for gremlins (Go), cargo-mutants (Rust) and mutmut (Python).

A criterion that must hold for every input (a round trip, an invariant, agreement with a simple oracle) becomes a property test that generates hundreds of inputs and shrinks a failure to a minimal counterexample. Implement's `properties.md` gives deterministic runs for Hypothesis, fast-check, rapid and proptest, each with a fixed seed and no failure file, so the check that runs it gives the same verdict every time. Maestro's own `check` parser and approval fingerprint are covered this way, with `testing/quick` and a fixed seed.

## Development

```sh
test -z "$(gofmt -l .)"
go vet ./...
go test -race -count=1 ./...
go build ./cmd/maestro
python3 -B -m unittest discover -s tests
```

`bash scripts/token-bench.sh` (needs pytest) measures, without model calls, how much test output `maestro run` keeps out of the context on a throwaway project with a failing suite. `AGENTS.md` lists the full verification.

The checks exercise lifecycle handling with local fixtures and validate plugin layout without model calls. Installation was checked with Claude Code 2.1.316 and Codex 0.169.0. Token columns were checked against real Claude Code transcripts; live model comparisons between workflow variants were outside the available validation environment.
