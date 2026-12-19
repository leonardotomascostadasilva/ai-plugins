# Maestro

Skills, agents and one guard hook for Claude Code: refine → tasks → implement → verify → review → pr, with diagnose for bugs and factory to run approved tickets unattended.

## Install

In Claude Code:

```
/plugin marketplace add leonardotomascostadasilva/ai-plugins
/plugin install maestro@maestro
```

Update later with `/plugin marketplace update maestro`. The guard hook, which stops Claude from committing or pushing on the default branch, works in every repository with nothing to set up.

## Use

```sh
claude --agent maestro:maestro
```

The maestro agent picks one skill per stage and stops for your approvals. Each skill also works on its own (`/maestro:refine`, `/maestro:verify`, …).

It works in windows, so no conversation grows past one stage: refine, tasks, one ticket, one diagnosis or the PR. At the end of each window it writes a handoff to the git directory and asks you to run `/clear` and say *continue*; the next window starts from the handoff, not from the old conversation.

Once the tickets are approved, `/maestro:factory` runs them with no `/clear` at all: each ticket gets its own headless `claude -p` session for implement, verify and review, and the factory stops at the first one that is blocked or fails. Rerun the same command to resume. Headless sessions cannot answer permission prompts, so allow the project's build and test commands in your settings, or pass a permission mode after `--`.

Every document the skills write (ADRs, glossary, spec, tickets, PR body) starts from a scaffold in [`templates/`](templates/): copy it, replace each `{{placeholder}}`, keep the rest.

Skills adapted from [Matt Pocock's skills](https://github.com/mattpocock/skills) (MIT, see `LICENSE-mattpocock`).
