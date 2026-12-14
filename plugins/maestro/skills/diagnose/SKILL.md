---
name: diagnose
description: Diagnose a hard bug or performance regression before fixing it.
disable-model-invocation: true
---

Follow [the phases](phases.md) in order; skip one only with a stated reason. Read the glossary and ADRs in the area. Redact secrets in everything you show.

1. Build a tight feedback loop: one command already run, red on this exact symptom, deterministic, fast, agent-runnable. No loop, no hypotheses.
2. Reproduce and minimise.
3. Rank three to five falsifiable hypotheses and show them.
4. Instrument one variable at a time with tagged logs.
5. Write the regression test at a correct seam, then fix.
6. Clean up.

Hand small fixes to implement, larger ones to tasks. Report the confirmed cause, evidence and the loop command.
