---
name: refine
description: Turn a feature or change request into a concise specification, choosing the right refinement mode.
disable-model-invocation: true
---

Pick one mode and say which:

- [grilling](grilling.md): the default, for a plan that fits one session.
- Grilling with docs: follow both [grilling](grilling.md) and [domain-modeling](domain-modeling.md), building the glossary and ADRs as you go.
- [wayfinder](wayfinder.md): a huge chunk of work, more than one session can hold.
- [to spec](spec.md): the conversation already settled it; synthesize without interviewing.

Once grilling, with or without docs, settles, or a wayfinder map whose destination is a spec is done, finish with [to spec](spec.md). Publish it as an issue only once the user approves. Unless refinement only was asked, then offer [tasks](../tasks/SKILL.md) to split that issue into sub-issues. Stop before implementation.
