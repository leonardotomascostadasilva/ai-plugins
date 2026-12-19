---
name: verify
description: Verify changes against approved criteria and checks. Maestro stage; only on request.
---

Use the approved criteria and task verification steps. With a `checks` block, run `bash "${CLAUDE_SKILL_DIR}/scripts/check.sh" <ticket file>` first: exit 0 settles those criteria, output as evidence; 1 names open checks to work on; 3: unapproved checks, ask the user. Never edit a check to pass. Verify other criteria as a consumer through the application or its public interface when applicable, reusing project commands, fixtures and `sh "${CLAUDE_SKILL_DIR}/scripts/run.sh" <command>` for verbose builds. For each, give the command or interaction, observed result and evidence path. Separate failures from checks you could not run; keep actionable diagnostics and blockers. Stop once each criterion has an evidenced outcome or stated blocker.
