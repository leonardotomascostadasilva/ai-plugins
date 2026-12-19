# Maestro

Skills and agents for Claude Code: refine → tasks → implement → verify → review → pr, with diagnose for bugs and factory to run approved tickets unattended.

## Install

In Claude Code:

```
/plugin marketplace add leonardotomascostadasilva/ai-plugins
/plugin install maestro@maestro
```

Update later with `/plugin marketplace update maestro`.

## Protect the default branch

Maestro ships no hook. Protect the default branch where it counts, on the remote: turn on branch protection in GitHub (Settings → Branches) so nobody, Claude included, pushes to it directly.

To also stop Claude before it tries, add deny rules to `~/.claude/settings.json` (every repository) or a project's `.claude/settings.json`, as this repository does in [its own](.claude/settings.json):

```json
{
  "permissions": {
    "deny": [
      "Bash(git push origin main:*)",
      "Bash(git push origin master:*)",
      "Bash(git push --force:*)",
      "Bash(git push -f:*)",
      "Bash(git commit --no-verify:*)",
      "Bash(git commit -n:*)",
      "Bash(git push --no-verify:*)"
    ]
  }
}
```

The rules match the command's text, so they cannot tell which branch is checked out: a plain `git commit` on `main` still goes through, and so does a variant such as `git -C dir push origin main`. Branch protection catches what reaches the remote. The factory refuses to start on the default branch.

## Use

```sh
claude --agent maestro:maestro
```

The maestro agent picks one skill per stage and stops for your approvals. Each skill also works on its own (`/maestro:refine`, `/maestro:verify`, …).

It works in windows, so no conversation grows past one stage: refine, tasks, one ticket, one diagnosis or the PR. At the end of each window it writes a handoff to the git directory and asks you to run `/clear` and say *continue*; the next window starts from the handoff, not from the old conversation.

Once the tickets are approved, `/maestro:factory` runs them with no `/clear` at all: each ticket gets its own headless `claude -p` session for implement, verify and review, and the factory stops at the first one that is blocked or fails. Rerun the same command to resume. Headless sessions cannot answer permission prompts, so allow the project's build and test commands in your settings, or pass a permission mode after `--`.

Every document the skills write (ADRs, glossary, spec, tickets, PR body) starts from a scaffold in [`templates/`](templates/): copy it, replace each `{{placeholder}}`, keep the rest.

Skills adapted from [Matt Pocock's skills](https://github.com/mattpocock/skills) (MIT, see `LICENSE-mattpocock`).
