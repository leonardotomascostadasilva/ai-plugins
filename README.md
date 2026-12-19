# Maestro

Skills, agents and one guard hook for Claude Code: refine → tasks → implement → verify → review → pr, with diagnose for bugs.

## Install

Copy the three folders into a project's `.claude/` (shared with the team) or into `~/.claude/` (just you):

```sh
git clone https://github.com/leonardotomascostadasilva/ai-plugins /tmp/maestro
cp -r /tmp/maestro/skills /tmp/maestro/agents /tmp/maestro/hooks .claude/
```

Then, in the project, run `/setup` once: it writes `docs/agents/` and wires the guard hook into `.claude/settings.json`.

## Use

```sh
claude --agent maestro
```

The maestro agent picks one skill per stage and stops for your approvals. Each skill also works on its own (`/refine`, `/verify`, …).

Skills adapted from [Matt Pocock's skills](https://github.com/mattpocock/skills) (MIT, see `LICENSE-mattpocock`).
