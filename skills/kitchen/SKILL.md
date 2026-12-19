---
name: kitchen
description: Show how to run Maestro's kitchen (questions and cooking stations in separate terminal tabs, with a subscription budget) and where the work stands. Maestro stage; only on request.
---

The kitchen is `python3 "${CLAUDE_SKILL_DIR}/scripts/kitchen.py"`. It runs in the user's own terminal tabs and spends no tokens itself:

- `status [--probe]`: branch, the subscription's 5-hour and 7-day windows, whether the budget lets a ticket start, the cooked tickets and the handoff's next step. `--probe` refreshes the windows with a tiny haiku session.
- `ask [topic]`: the questions station (the `maestro:asker` agent) in that tab, for refine while other tabs cook.
- `cook <tickets>`: the factory, each ticket in a fresh headless `maestro:cook` session, pausing before the windows run out.

Run `status` yourself and report it. Then give the user, with the absolute path, an alias for their shell profile and the command for the next step:

```sh
alias kitchen='python3 <absolute path of scripts/kitchen.py>'
```

A new session costs about 25 thousand tokens before any work, so suggest a separate tab for a whole stage (a refinement, a batch of tickets), not for a small question.
