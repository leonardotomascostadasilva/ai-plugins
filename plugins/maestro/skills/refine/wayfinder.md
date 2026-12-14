# Wayfinder

Use when a loose idea is too big for one session and the way to the **destination** is not visible yet. Plan, don't build: each ticket resolves a decision, and the map is done when nothing is left to decide before implementation.

## The map

One issue on the repository's tracker, labelled `wayfinder:map`, or `.scratch/<effort>/map.md` when no tracker is configured. Its decision tickets are child issues. The map is an index; each decision lives only in its ticket.

```markdown
## Destination

<the spec, decision or change this effort reaches, in one or two lines>

## Notes

<domain, standing preferences, modes every session should use>

## Decisions so far

- [<closed ticket title>](link): <one-line gist>

## Not yet specified

<fog: in-scope questions not sharp enough to ticket yet>

## Out of scope

- [<closed ticket title>](link): <why it is beyond the destination>
```

Refer to tickets by title, with the link inside the title, never by bare number.

## Tickets

Each ticket body is a `## Question` sized to one session, labelled `wayfinder:research` (agent looks up facts alone), `wayfinder:grilling` (conversation in docs mode, the default) or `wayfinder:task` (work that unblocks a decision). Use the tracker's native blocking links. The **frontier** is every open, unblocked, unassigned ticket. Claim a ticket by assigning it before any work.

Ticket when the question can be stated precisely, even if blocked. Otherwise leave it in **Not yet specified**.

## Chart the map

1. Grill to name the destination.
2. Grill breadth-first for open decisions. If there is no fog, skip the map and return to grilling.
3. Create the map, then the tickets you can specify, then wire blocking links in a second pass with real ids.
4. Stop. Charting resolves nothing.

## Work the map

1. Load the map, not every ticket.
2. Take the named ticket or the first frontier ticket and claim it.
3. Resolve it as its label says. Resolve one ticket per session, except research.
4. Post the answer as a comment, close the ticket and add it to **Decisions so far**.
5. Ticket newly sharp questions, clear that fog, and close anything now past the destination into **Out of scope**.

When the frontier is empty, write the specification from the decisions.
