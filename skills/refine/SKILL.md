---
name: refine
description: Turn a request into an approved spec and tickets on the project's tracker, exploring the codebase and docs in parallel, then choosing by the work's size between a grilling interview with docs and wayfinder. Use when the user brings an idea, a feature or a vague request; the first stage, before implement.
---

Read the `### Issue tracker` section of the project's `CLAUDE.md`; without it, tell the user to add one from the Maestro README's templates and stop.

## 1. Explore in parallel

Before the first question, find the facts the request will need, so the interview asks only for decisions. List the open fact questions (which modules the request touches, how a similar feature was built, what an external API or library documents, what `GLOSSARY.md` and the ADRs already settle), then dispatch them **all at once**, one subagent per question, each with a fresh context and in the background:

- questions about this codebase: an `Explore` subagent each;
- questions about documentation, third-party APIs or standards: a subagent that follows [research.md](research.md); give it that file's full path.

Keep to at most five at a time. While they run, read `GLOSSARY.md` and the ADRs yourself. When they report, merge the findings into a short brief of facts with their sources, and use it from the first round on. Later fact questions that come up in the interview go out the same way, in parallel, never to the user.

## 2. Choose the path

Choose one path by the size of the work, say in one line which and why, then follow it. Ask the user only when the request leaves the size open.

- **One session can hold it**: one feature or change whose destination is clear enough to interview about. Read [grilling.md](grilling.md) and [domain-modeling.md](domain-modeling.md) and follow both: a relentless interview that also writes the glossary and ADRs as decisions settle. When it settles, follow [to-spec.md](to-spec.md), then [to-tickets.md](to-tickets.md). Each asks for approval before it publishes.
- **Too big for one session**: several features or areas, a destination still in fog, or decisions that wait on research or a prototype. Read [wayfinder.md](wayfinder.md) and follow it, passing on the brief; its research tickets run in parallel. Once its map is resolved into a spec, finish with [to-tickets.md](to-tickets.md).

When the user names an existing wayfinder map, skip the choice: follow [wayfinder.md](wayfinder.md) to work through that map, and explore in parallel only what its next ticket needs.

If the grilling shows the work is bigger than one session, stop and switch to wayfinder; carry over what was already decided.

When the tickets are published, say which tickets have no blocking edge between them: those are the ones `implement` can run in parallel.

End with exactly these lines:

```
Done: <the spec and tickets published, one line; the tickets that can run in parallel>
Next: /clear, then /maestro:implement (add "in parallel" to run the independent tickets at once); a cheaper model such as Sonnet (/model sonnet) is enough from here
Open: <a question or blocker for the user, or none>
```
