---
name: verify
description: Execute acceptance checks when the harness has no native behavioral verification.
disable-model-invocation: true
---

Use the approved criteria and task verification steps. Run the application or its public interface as a consumer when applicable. Reuse project commands and fixtures. With `maestro` on PATH, run verbose builds and suites through `maestro run --` and cite its log path as evidence. For each criterion give the actual command or interaction, observed result and any evidence path. Distinguish failures from checks you could not run. Preserve actionable diagnostics and blockers. Stop once each criterion has an evidenced outcome or a stated blocker.
