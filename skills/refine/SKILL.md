---
name: refine
model: opus
description: Turn a request into an approved spec and tickets on the project's tracker, choosing by its size between a grilling interview and wayfinder. Use when the user brings an idea, a feature or a vague request; the first stage, before implement.
---

Read the `### Issue tracker` section of the project's `CLAUDE.md`; without it, tell the user to add one from the Maestro README's templates and stop.

Choose one path by the size of the work, say in one line which and why, then follow it. Ask the user only when the request leaves the size open.

- **One session can hold it**: one feature or change whose destination is clear enough to interview about. Call the Skill tool twice, for "grilling" and "domain-modeling": a relentless interview that also writes the glossary and ADRs as decisions settle. When it settles, call the Skill tool for "to-spec", then for "to-tickets". Each asks for approval before it publishes.
- **Too big for one session**: several features or areas, a destination still in fog, or decisions that wait on research or a prototype. Read [wayfinder](../wayfinder/SKILL.md) and follow it; once its map is resolved into a spec, finish with "to-tickets".

If the grilling shows the work is bigger than one session, stop and switch to wayfinder; carry over what was already decided.

End with exactly these lines:

```
Done: <the spec and tickets published, one line>
Next: start a Claude Code project with this spec and these tickets (README: "Running the tickets in parallel"), or /clear then /maestro:implement for one ticket at a time
Open: <a question or blocker for the user, or none>
```
