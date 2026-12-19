# Maestro

Skills, agents and one guard hook for Claude Code: refine → tasks → implement → verify → review → pr, with diagnose for bugs.

## Install

In Claude Code:

```
/plugin marketplace add leonardotomascostadasilva/ai-plugins
/plugin install maestro@maestro
```

Update later with `/plugin marketplace update maestro`. The guard hook, which stops Claude from committing or pushing on the default branch, works in every repository with nothing to set up.

Then, in each project, run `/maestro:setup` once: it writes `docs/agents/` (issue tracker, domain docs, coding standards, guard rails).

## Use

```sh
claude --agent maestro:maestro
```

The maestro agent picks one skill per stage and stops for your approvals. Each skill also works on its own (`/maestro:refine`, `/maestro:verify`, …).

Skills adapted from [Matt Pocock's skills](https://github.com/mattpocock/skills) (MIT, see `LICENSE-mattpocock`).
