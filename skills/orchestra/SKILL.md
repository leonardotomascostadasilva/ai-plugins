---
name: orchestra
description: Show how to run Maestro's orchestra (the composer and the players in separate terminal tabs, within a subscription budget) and where the work stands. Maestro stage; only on request.
---

The orchestra is `python3 "${CLAUDE_SKILL_DIR}/scripts/orchestra.py"`. It runs in the user's own terminal tabs and spends no tokens itself:

- `status [--probe]`: branch, the subscription's 5-hour and 7-day windows, whether the budget lets a ticket start, the tickets played and the handoff's next step. `--probe` refreshes the windows with a tiny haiku session.
- `compose [topic]`: the composer (the `maestro:composer` agent) in that tab, for refine while other tabs play.
- `play <tickets>`: the factory, each ticket in a fresh headless `maestro:player` session, pausing before the windows run out.

Run `status` yourself and report it. Then give the user, with the absolute path, an alias for their shell profile and the command for the next step:

```sh
alias orchestra='python3 <absolute path of scripts/orchestra.py>'
```

A new session costs about 25 thousand tokens before any work, so suggest a separate tab for a whole stage (a refinement, a batch of tickets), not for a small question.
