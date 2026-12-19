---
name: verify
description: Execute acceptance checks when the harness has no native behavioral verification.
disable-model-invocation: true
---

Use the approved criteria and task verification steps. With a `checks` block and `maestro` on PATH, run `maestro check <ticket file>` first: exit 0 settles those criteria, output as evidence; 1 names open checks to work on; 3: unapproved checks, ask the user. Never edit a check to pass. Verify other criteria as a consumer through the application or its public interface when applicable, reusing project commands, fixtures and `maestro run --` for verbose builds. For each, give the command or interaction, observed result and evidence path. Separate failures from checks you could not run; keep actionable diagnostics and blockers. Stop once each criterion has an evidenced outcome or stated blocker.
