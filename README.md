# Maestro

Skills, agents and one guard hook for Claude Code: refine → tasks → implement → verify → review → pr, with diagnose for bugs.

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

Every document the skills write (ADRs, glossary, spec, tickets, PR body) starts from a scaffold in [`templates/`](templates/): copy it, replace each `{{placeholder}}`, keep the rest.

Skills adapted from [Matt Pocock's skills](https://github.com/mattpocock/skills) (MIT, see `LICENSE-mattpocock`).
