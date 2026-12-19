---
name: verify
description: Verify changes against approved criteria and checks. Maestro stage; only on request.
---

Use the approved criteria and task verification steps. With a `checks` block, run `python3 "${CLAUDE_SKILL_DIR}/scripts/check.py" <ticket file>` first (a tracker issue: save its body first): exit 0 settles those criteria, output as evidence; 1 names open checks to work on. Never edit an approved check; a wrong one goes back to the user. Verify other criteria as a consumer through the application or its public interface when applicable, reusing project commands, fixtures and `python3 "${CLAUDE_SKILL_DIR}/scripts/run.py" <command>` for verbose builds. For each, give the command or interaction, result and evidence path. Separate failures from checks you could not run; keep diagnostics and blockers. Stop once each criterion has an evidenced outcome or stated blocker.
