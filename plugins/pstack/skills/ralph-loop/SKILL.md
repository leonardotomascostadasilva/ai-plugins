---
name: ralph-loop
description: Run a bounded iterative engineering task using approved local autopilot and independent completion checks.
---

# Ralph Loop

Read the native provider bridge and references/local-loop.md. Use the existing engineering autopilot; do not create another scheduler or a Cursor stop hook.

Establish the approved specification, exact configuration digest, task plan, independent checks, protected regression paths, model, timeout and positive token budget. Obtain explicit authorization for subprocess execution before invoking engineering autopilot PROJECT RUN CONFIG --execute.

The scheduler owns attempts, evidence and completion. Do not retry it blindly when blocked. Inspect engineering orchestrate PROJECT RUN and persisted attempt evidence. A successful task loop is not release approval; final review and delivery gates remain required. Never claim a textual completion promise as evidence.
