---
name: refine
description: Turn a request into an approved spec and tickets on the project's tracker, exploring, validating and drafting tickets in parallel subagents on its own, then choosing by the work's size between a grilling interview with docs and wayfinder. Use when the user brings an idea, a feature or a vague request, in English or Portuguese ("refinar", "refinamento", "refine isso", "quero uma feature"); the first stage, before implement.
---

Read the `### Issue tracker` section of the project's `CLAUDE.md`; without it, tell the user to add one from the Maestro README's templates and stop.

Parallel work in this skill is automatic: whenever two or more pieces of work below do not depend on each other, dispatch them at once as subagents, without asking the user and without waiting for a trigger word. Keep to at most five running at a time. Talk to the user in the language they wrote in; tracker content follows the project's conventions.

## 1. Explore in parallel

Before the first question, find the facts the request will need, so the interview asks only for decisions. List the open fact questions (which modules the request touches, how a similar feature was built, what an external API or library documents, what `GLOSSARY.md` and the ADRs already settle), then dispatch them **all at once**, one subagent per question, each with a fresh context and in the background:

- questions about this codebase: an `Explore` subagent each;
- questions about documentation, third-party APIs or standards: a subagent that follows [research.md](research.md); give it that file's full path.

While they run, read `GLOSSARY.md` and the ADRs yourself. When they report, merge the findings into a short brief of facts with their sources, and use it from the first round on. Later fact questions that come up in the interview go out the same way, in parallel, never to the user.

As soon as the brief exists, start one more background subagent, the **validator**: give it the brief and have it re-check each fact against the source it cites (the file, the doc page), reporting any fact that is wrong, stale or unsupported. Do not wait for it: start the interview, and when it reports, correct the brief and say in one line what changed if an earlier answer relied on it.

## 2. Choose the path

Choose one path by the size of the work, say in one line which and why, then follow it. Ask the user only when the request leaves the size open.

- **One session can hold it**: one feature or change whose destination is clear enough to interview about. Read [grilling.md](grilling.md) and [domain-modeling.md](domain-modeling.md) and follow both: a relentless interview that also writes the glossary and ADRs as decisions settle. When it settles, follow [to-spec.md](to-spec.md), then [to-tickets.md](to-tickets.md). Each asks for approval before it publishes.
- **Too big for one session**: several features or areas, a destination still in fog, or decisions that wait on research or a prototype. Read [wayfinder.md](wayfinder.md) and follow it, passing on the brief; its research tickets run in parallel. Once its map is resolved into a spec, finish with [to-tickets.md](to-tickets.md).

When the user names an existing wayfinder map, skip the choice: follow [wayfinder.md](wayfinder.md) to work through that map, and explore in parallel only what its next ticket needs.

If the grilling shows the work is bigger than one session, stop and switch to wayfinder; carry over what was already decided.

## 3. Spec and tickets in parallel

While following [to-spec.md](to-spec.md) and [to-tickets.md](to-tickets.md), run these in parallel subagents instead of in sequence:

- **Spec review**: once the spec is drafted, and while you check the seams with the user, an `Explore` subagent checks the draft against the codebase: every module and interface it names exists or is clearly new, the seams are reachable, and nothing contradicts `GLOSSARY.md` or an ADR. Fix what it finds before publishing.
- **Ticket drafts**: once the user approves the breakdown, start one subagent per ticket, all at once. Give each the spec in full, its slice (title, blocking edges, what it delivers), the ticket template from `to-tickets.md`, the project's `### Issue tracker` section and the glossary. Tell it that the tracker's format wins over the template: every line the tracker requires (such as `Status:` and `Blocked by:` for the local tracker, or the label and links for Jira) must be in the ticket. Have it return the ticket's text plus the areas of the code it expects to change. It must not touch the tracker. Then publish the returned tickets yourself, in dependency order, since a ticket can only name blockers that already exist.
- **Overlap check**: from the expected areas, find tickets with no blocking edge between them that would still change the same files. Two such tickets would conflict when `implement` runs them in parallel: add a blocking edge between them (the one delivering less waits) and say so when you publish.

Wayfinder's research tickets already run in parallel; resolve independent grilling tickets one after another, since each needs the user.

When the tickets are published, say which tickets have no blocking edge between them: those are the ones `implement` will run in parallel on its own.

End with exactly these lines:

```
Done: <the spec and tickets published, one line; the tickets that can run in parallel>
Next: /clear, then /maestro:implement, which runs the independent tickets in parallel on its own; a cheaper model such as Sonnet (/model sonnet) is enough from here
Open: <a question or blocker for the user, or none>
```
