# Grilling with docs

Run [grilling](grilling.md) and actively build the domain model while you do: challenge terms, invent edge cases, and write the glossary and decisions down the moment they settle. Reading `GLOSSARY.md` for vocabulary is not this mode; this mode changes the model.

## Where the docs live

Follow `docs/agents/domain.md` when it exists.

Most repositories have one context: `GLOSSARY.md` at the root and ADRs in `docs/adr/`. When `GLOSSARY-MAP.md` exists, the repository has several contexts, each with its own `GLOSSARY.md` and `docs/adr/`, and system-wide ADRs stay in the root `docs/adr/`. Infer which context the topic belongs to; ask when unclear. Create files only when there is something to write.

## During the session

- **Challenge against the glossary.** When the user uses a term differently from `GLOSSARY.md`, say so at once: "The glossary defines cancellation as X, but you seem to mean Y. Which is it?"
- **Sharpen fuzzy language.** When a term is vague or overloaded, propose one precise canonical term.
- **Discuss concrete scenarios.** Stress-test relationships with invented edge cases that force precise boundaries between concepts.
- **Cross-reference with the code.** When the user states how something works, check the code. Surface contradictions: "The code cancels whole orders, but you said partial cancellation is possible. Which is right?"
- **Update the glossary inline.** Write each resolved term immediately, never in a batch.
- **Offer ADRs sparingly.** Only when the decision is hard to reverse, surprising without context and the result of a real trade-off. If any of the three is missing, skip it.

Never rename code during refinement; note mismatches in the specification.

## Glossary format

```markdown
# <Context name>

<One or two sentences on what this context is and why it exists.>

## Language

**Order**:
A request from a **Customer** to buy one or more products.
_Avoid_: Purchase, transaction

**Invoice**:
A request for payment for an **Order**, sent to its **Customer** after delivery.
_Avoid_: Bill, payment request
```

- Be opinionated: pick the best word and list the others under `_Avoid_`.
- Define what a term is, not what it does, in one or two sentences.
- Bold other glossary terms inside a definition.
- Include only concepts specific to this domain, never general programming concepts.
- Group terms under subheadings when clusters emerge.
- Keep it free of implementation details. It is a glossary, not a spec or scratch pad.

A `GLOSSARY-MAP.md` lists each context with a link and one line, then the relationships between them, such as "Ordering → Fulfillment: Ordering emits `OrderPlaced`; Fulfillment consumes it to start picking".

## ADR format

ADRs are `docs/adr/NNNN-slug.md`, numbered after the highest existing one.

```markdown
# <Short title of the decision>

<One to three sentences: the context, what we decided, and why.>
```

An ADR can be one paragraph. Add **Considered options** only when the rejected alternatives are worth remembering, and **Consequences** only for non-obvious downstream effects.

Good candidates: architectural shape, integration patterns between contexts, technology with lock-in, boundary and ownership decisions, deliberate deviations from the obvious path, constraints invisible in the code, and non-obvious rejected alternatives.

When the code moves on from an ADR, write a new ADR for the new decision, list the old approach under its Considered options with why it was dropped, and delete the old ADR; git keeps it. Delete any ADR that fails the bar above.
