# Maestro

Skills, agents and one hook for Claude Code: refine → tasks → implement → verify → review → pr, with diagnose for bugs and factory to run approved tickets unattended.

## Install

The scripts need Python 3.9 or later on macOS or Linux.

In Claude Code:

```
/plugin marketplace add leonardotomascostadasilva/ai-plugins
/plugin install maestro@maestro
```

Update later with `/plugin marketplace update maestro`.

## Use

```sh
claude --agent maestro:maestro
```

The maestro agent picks one skill per stage and stops for your approvals. Each skill also works on its own (`/maestro:refine`, `/maestro:verify`, …).

It works in windows, so no conversation grows past one stage: refine, tasks, one ticket, one diagnosis or the PR. At the end of each window it writes a handoff to `.maestro/handoff.md`, a folder git ignores, and asks you to run `/clear` and say *continue*; the next window starts from the handoff, not from the old conversation.

Once the tickets are approved, `/maestro:factory` runs them with no `/clear` at all: each ticket gets its own headless `claude -p` session for implement and verify, one more session reviews the whole branch once at the end, and the factory stops at the first one that is blocked or fails. Rerun the same command to resume. Headless sessions cannot answer permission prompts, so allow the project's build and test commands in your settings, or pass a permission mode after `--`.

## Orchestra

The orchestra runs the composer and the players in separate terminal tabs and watches your subscription, so you can refine one thing while another is played:

| Role | Agent | Runs | Does |
| --- | --- | --- | --- |
| Composer | `maestro:composer` (sonnet) | interactive, its own tab | refine: interview, the specification (the score) |
| Player | `maestro:player` (sonnet) | headless, one fresh session per ticket, then one for the branch review | implement and verify per ticket; review once per branch |
| Reviewers | `maestro:reviewer` (sonnet) | subagents of the player, in the branch review | the Standards and Spec axes |
| Maestro | `maestro:maestro` | interactive | conducts when you want to talk it through |

`/maestro:orchestra` gives you the alias. Then, from any tab:

```sh
orchestra status            # windows used, budget, tickets played, next step (--probe refreshes the windows)
orchestra compose "<topic>" # the composer in this tab
orchestra play .scratch/<feature>/issues   # play approved tickets, pausing before the windows run out
```

The orchestrator is Python and spends no tokens. Each session reports the 5-hour and 7-day windows of your subscription; `play` pauses before a ticket while the 5-hour window is at or above 80% or the week is used more than 10% ahead of its elapsed time. A new session costs about 25 thousand tokens before any work, so give a whole stage its own tab, not a small question.

Build and test commands run through `run.py` on their own: the plugin's hook rewrites a single `pytest`, `npm test`, `go test`, `dotnet test`, `cargo test`, `make` and the like into `python3 '<plugin>/skills/verify/scripts/run.py' <command>`, so Claude reads a short digest and the full output waits in a log under `.git/maestro-runs/`. Pipes, redirects, command lists, background runs and `--watch` or `--pdb` runs stay as they are. Set `MAESTRO_WRAP=0` to turn it off.

The hook follows your permissions: it wraps a command only when an allow rule in your settings files (`~/.claude/settings.json`, the project's `.claude/settings.json` or `.claude/settings.local.json`) already permits it, or the session bypasses permissions, and no deny rule matches it. Anything else runs unwrapped through the normal flow, so the hook adds no prompt and grants nothing new. Rules passed with `--allowedTools` or `--disallowedTools` count too: the hook reads them from the arguments of the `claude` process that runs it.

## Settings

A plugin cannot ship permission rules, so put them in each project:

- Copy [`templates/settings.json`](templates/settings.json) to `.claude/settings.json` and adjust it. It allows read-only git commands, denies pushes to `main` or `master`, force pushes, `--no-verify`, `commit -n` and changing `core.hooksPath`, and blocks reading `.env`, keys and `secrets/`. Its `sandbox` block confines Bash to the project and lets network traffic reach only the listed domains; sandboxed commands run without a prompt (`autoAllowBashIfSandboxed`). On Linux the sandbox needs `bubblewrap` and `socat`; without them Claude Code warns and runs unsandboxed. This repository uses the same permissions in its own [`.claude/settings.json`](.claude/settings.json).
- A permission rule cannot tell which branch is checked out, so a git hook refuses commits on the default branch: copy [`templates/githooks/`](templates/githooks/) to `.githooks/` and run `git config core.hooksPath .githooks` once per clone. The settings deny `--no-verify`, so Claude cannot skip it. This repository ships it in [`.githooks/`](.githooks/).

Every document the skills write (ADRs, glossary, spec, tickets, PR body) starts from a scaffold in [`templates/`](templates/): copy it, replace each `{{placeholder}}`, keep the rest.

Skills adapted from [Matt Pocock's skills](https://github.com/mattpocock/skills) (MIT, see `LICENSE-mattpocock`).
