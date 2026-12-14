---
name: refine
description: Turn a feature or change request into a concise specification, choosing the right refinement mode.
disable-model-invocation: true
---

Inspect relevant code and repository rules, then pick one mode and say which:

- [grilling](grilling.md): the default, for a plan that fits one session.
- [grilling with docs](docs.md): grilling, plus when domain terms are fuzzy or a decision deserves an ADR.
- [wayfinder](wayfinder.md): the way is foggy and the work needs more than one session.

Switch modes when the conversation shows a better fit. Resolve facts from the code yourself. Surface risky or irreversible decisions.

Return a short specification with objective, scope, decisions, observable acceptance criteria and unresolved blockers. Stop before implementation.
