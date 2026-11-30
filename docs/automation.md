# Opt-in routines

Keep automation project-local and deterministic. Start with existing CI and the project's verification skill. Only add a hook for a demonstrated recurring failure; choose the smallest event and command that can detect it. Review permissions, timeout, failure behavior and platform support. Never install hooks that silently grant permissions, push, merge or deploy.

Suggested routines: run focused formatting checks after edits where inexpensive; verify a candidate before delivery; review repeated failures and propose improvements through `engineering:reflect`. Use the host's native scheduler or CI for recurring work. These routines are guidance, not active hooks. See https://code.claude.com/docs/en/hooks.
