---
name: setup-maestro
description: Configure local model choices for each Pstack role.
---

Read the [provider bridge](../maestro-mode/references/provider-bridge.md). Identify the active provider and confirm available model IDs. Read the project's `.maestro/models.json` if present.

Show current choices and ask which roles to change. Preserve unmodified roles. Panel roles accept an ordered list. After confirmation, validate the chosen IDs and write the provider and role map to `.maestro/models.json`. Leave unavailable choices unresolved and use provider defaults for roles without overrides. Report the file that changed.
