---
name: refine
description: Grill the user about a card, feature or vague request until every decision is settled, keeping the glossary and ADRs along the way, and end with a short summary in the chat. Use before implementing, in English or Portuguese ("refinar", "refinamento", "refine isso", "quero uma feature").
---

Interview the user until you share an understanding of the change. Talk in the language they wrote in.

Keep it cheap and in proportion to the change:

- Work in this conversation: start no subagents, and write no spec, tickets or plan file (the one exception is [Changing windows](#changing-windows)). `implement` runs next in this same conversation and reuses what you read here.
- Read only the code the change touches, searching before opening whole files. Read `GLOSSARY.md` and the ADRs of that area if they exist.
- A small, clear change may need one round of questions, or none. Never invent questions to fill a round.

## The interview

**Facts are yours to find; decisions are the user's.** Look up anything the code or docs can answer, and ask only for decisions that change what gets built, including which behaviours the tests must cover when that is not obvious.

Ask in rounds. Each round holds every question that can be answered now; a question that depends on another open one waits for a later round. Number the questions and word each so that "yes" accepts your recommendation:

```
❓ **Q1** - **<title>**: <question>

➡️ <your recommended answer>
```

Raise contradictions as you find them: between what the user says and what the code does, or between a term they use and `GLOSSARY.md`.

If the change is clearly too big for one conversation, say so and propose how to split it into smaller cards, then refine only the first.

## Glossary and ADRs

Most changes need neither. Write them only when there is something to record:

- **Glossary**: when a domain term is settled or corrected, update `GLOSSARY.md` following [GLOSSARY-FORMAT.md](GLOSSARY-FORMAT.md). No implementation details.
- **ADR**: offer one only when the decision is hard to reverse, surprising without context and the result of a real trade-off. Follow [ADR-FORMAT.md](ADR-FORMAT.md).

## Finish

When no decision is open, summarise in at most ten lines: what changes, what stays out, and the behaviours to test. Do not write code until the user confirms. End with:

```
Next: /maestro:implement, in this same conversation (to continue in another window, say "salvar" first)
```

## Changing windows

Only when the user asks to save the refinement or to continue in another window ("salvar", "salva isso", "vou trocar de janela"), write `.scratch/refine-<slug>.md`, in at most 40 lines: the summary, each decision with its reason when that is not obvious, the behaviours to test, any question still open, and the paths of the files that matter with one line on each, so that the next conversation does not have to search for them. Never commit it. Then end with this instead:

```
Saved: .scratch/refine-<slug>.md
Next: /clear, then /maestro:implement <slug>
```
