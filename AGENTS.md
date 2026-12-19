# Maestro

Keep the plugin to `skills/`, `agents/` and `hooks/`. Keep the workflow in skills, the routing in the maestro agent, and use native harness features before writing code. Add a script only where a program's verdict saves tokens, in POSIX `sh` and `awk` (bash only where process groups need it), next to the skill that uses it. Put project-specific rules in the consumer repository, under its `docs/agents/`.

Before delivery, run the development checks in README.md. Verify behavior against the approved acceptance criteria and obtain independent review of the final diff. Keep irreversible actions subject to explicit approval.

## Verify

`/verify` for this repository runs these from the root and reports each as pass, fail or not run:

1. Plugin and scripts: `python3 -B -m unittest discover -s tests`.
   - `PluginTest` checks the layout (no Go), the skill set, each `SKILL.md` at most 1100 characters and 130 words, the agent's routing and which skills it may invoke, the manifests, the single guard hook, and the read-only Sonnet reviewer at most 90 words.
   - `GuardTest` runs the guard's scenarios under every awk installed.
   - `CheckScriptTest` and `RunScriptTest` cover `check.sh` (parsing, a seeded round trip, approvals, verdicts, process cleanup, the documented checks) and `run.sh`.
   - `TokenAuditTest` checks that `audit.sh` is deterministic and read-only.
2. Token budget: `bash scripts/token-bench.sh` measures raw versus `run.sh` output on a throwaway project with a known failing suite (needs pytest). Report the table; a drop in `saved` is a regression.
3. When skills or agents changed, diff the instruction bytes against the base (`git diff --stat`), and confirm that no rule or link was lost.
