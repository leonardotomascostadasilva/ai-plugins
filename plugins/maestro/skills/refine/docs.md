# Grilling with docs

Run [grilling](grilling.md) and keep the domain docs current as decisions land.

## Glossary

When a term is vague, overloaded or used two ways, stop and pin it down with the user. Record it in the repository's `GLOSSARY.md`, creating it if missing:

```markdown
**<Term>**: <one-sentence definition in domain language>. Not to be confused with <near term>.
```

Use glossary terms in questions, specifications and later tickets. Never rename code during refinement; note the mismatch in the specification instead.

## ADRs

Write an ADR only for a decision that is hard to reverse, surprising without context, or a real trade-off between options. Use the repository's ADR folder, or `docs/adr/` if none exists, numbered in sequence:

```markdown
# <NNNN>: <decision as a short statement>

## Context

<forces and constraints at the time>

## Decision

<what we chose>

## Consequences

<what gets easier, what gets harder>
```

When a later decision changes an earlier one, write a new ADR that supersedes it and mark the old one superseded. Show each glossary entry and ADR to the user before writing it.
