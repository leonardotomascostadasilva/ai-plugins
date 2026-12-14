# Wayfinder

A loose idea has arrived, too big for one session and wrapped in fog: the way to the **destination** is not visible yet. Wayfinding finds that way instead of charging at the destination. Chart it as a **shared map** on the repository's tracker, then work its **decision tickets** one at a time until the route is clear.

Naming the destination is the first act of charting, and it shapes every ticket. It might be a specification to hand off, a decision to lock before planning, or a change made in place such as a data migration. The map works for any domain.

## Plan, don't do

Each ticket resolves a decision, and the map is done when nothing is left to decide before someone does the work. The pull to just do the work usually means you have reached the edge of the map and it is time to hand off to [tasks](../tasks/SKILL.md). An effort may override this in its **Notes** and carry execution into the map; otherwise produce decisions, not deliverables.

## Refer by name

Every map and ticket is an issue with a title. In everything a person reads, refer to it by title with the link inside it, never by a bare id: a wall of `#42, #43, #44` is illegible.

## The map

One issue labelled `wayfinder:map`, with its tickets as child issues. Use the tracker in `docs/agents/issue-tracker.md`, written by [setup](../setup/SKILL.md), for children, blocking, frontier, claim and resolve. With no tracker, use `.scratch/<effort>/map.md` and one file per ticket at `.scratch/<effort>/issues/<NN>-<slug>.md`.

The map is an **index**, not a store: each decision lives in exactly one place, its ticket. The map gists and links. Open tickets are not listed; they are found by query.

```markdown
## Destination

<what reaching the end looks like, in one or two lines; every session orients to it first>

## Notes

<domain, skills or modes every session should use, standing preferences for this effort>

## Decisions so far

- [<closed ticket title>](link): <one-line gist of the answer>

## Not yet specified

<in-scope fog you cannot ticket yet>

## Out of scope

- [<closed ticket title>](link): <gist and why it is beyond the destination>
```

## Tickets

Each ticket body is the question, sized to one session:

```markdown
## Question

<the decision or investigation this ticket resolves>
```

The answer is not part of the body; it is recorded on resolution. Link assets created while resolving, never paste them in.

Each ticket carries exactly one `wayfinder:<type>` label and no other labels, never a triage label such as `ready-for-agent`: these are decisions, not implementation work.

Claim a ticket by assigning it to the person driving the map, before any work, so concurrent sessions skip it. An open, unassigned ticket is unclaimed.

Use the tracker's native blocking links so the frontier shows in its own UI; fall back to a **Blocked by** section only when the tracker has none. A ticket is **unblocked** when every blocker is closed. The **frontier** is every open, unblocked, unclaimed ticket.

## Ticket types

A **HITL** ticket resolves only through a live exchange with the person, and the agent never answers the person's side. An **AFK** ticket is driven by the agent alone.

- **Research** (AFK): reads docs, third-party APIs or internal knowledge to surface a fact a decision waits on. A subagent with a fresh context resolves it and records findings on a throwaway `research/<name>` branch, pushed without a PR, linked from the ticket.
- **Prototype** (HITL): when "how should it look or behave" is the key question. Build the smallest throwaway prototype on a `prototype/<name>` branch, link it, and decide with the person.
- **Grilling** (HITL): conversation, the default. Use [grilling with docs](docs.md).
- **Task** (HITL or AFK): work that must happen before a decision can be made, such as signing up for a service to judge its API, getting access or moving data to see its shape. It earns its place by unblocking a decision. The agent does it where it can, otherwise hands the person a precise checklist. The answer records what was done and resulting facts later tickets need, such as where credentials live, new URLs or row counts.

## Fog of war

The map is deliberately incomplete. Beyond the tickets lies fog: decisions you can tell are coming but cannot pin down yet. Resolving a ticket clears the fog ahead of it.

Ticket a question when you can state it precisely now, even if it is blocked. Otherwise write it loosely in **Not yet specified**. Do not pre-slice fog into ticket-sized pieces; one patch may become several tickets or none. That section excludes what is decided, already ticketed or out of scope.

## Out of scope

The destination fixes the scope. Work beyond it is not fog and never graduates; it returns only if the destination is redrawn, as a fresh effort. When an existing ticket turns out to sit past the destination, close it and add one line under **Out of scope** with the gist, the reason and the link. Keep it out of **Decisions so far**, which records only the route walked.

## Chart the map

The person invokes with a loose idea.

1. **Name the destination** with [grilling with docs](docs.md). It fixes the scope, so settle it first.
2. **Map the frontier**: grill again breadth-first across the whole space, surfacing open decisions and first steps. If there is no fog and the journey fits one session, skip the map and ask the person how to proceed.
3. **Create the map** with Destination and Notes filled, Decisions so far empty and the fog sketched in **Not yet specified**.
4. **Create the tickets you can specify now**, then wire blocking links and cross-references in a second pass with real ids. A placeholder `#<n>` links to an unrelated issue.
5. **Start the research tickets** in parallel subagents.
6. Stop. Charting resolves nothing by hand.

## Work the map

The person invokes with a map and optionally a ticket. Without one, you pick.

1. Load the map, not every ticket body.
2. Take the named ticket or the first frontier ticket, and claim it.
3. Resolve it as its label says; the body never states the type. Fetch related or closed tickets on demand and use whatever **Notes** names. When in doubt, grill with docs.
4. Post the answer as a resolution comment, close the ticket and add a gist with link under **Decisions so far**.
5. Create and wire newly surfaced tickets, graduate fog the answer made specifiable and remove it from **Not yet specified**, rule anything past the destination out of scope, and update or delete tickets the decision invalidated.

Resolve one ticket per session, except research. Other sessions may work unblocked tickets in parallel, so expect concurrent edits.

When the frontier is empty and no fog remains, write the specification from the decisions and hand off to [tasks](../tasks/SKILL.md).
