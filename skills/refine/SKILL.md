---
name: refine
description: Grill the user about a card or feature with clickable questions, one small step at a time, until every decision is settled. Use before implementing, in English or Portuguese ("refinar", "refinamento", "refine isso", "quero uma feature").
---

Interview the user about the card or request until you share an understanding of it. Talk in the language they wrote in.

If they give a card number, read the card first; if you cannot reach it, ask them to paste it. Then read only the code it touches. Work in this conversation, without subagents.

**Facts are yours to find; decisions are the user's.** Never ask what the card, the code or the docs can answer, and never decide for the user.

## Asking

Ask every question with the `AskUserQuestion` tool, never as a list in the chat (only if the tool is unavailable, ask in text, one question at a time):

- Give each question 2 to 4 real alternatives, each with one line on what choosing it means. Put the one you recommend first, marked "(Recommended)" in the user's language. Do not add an "Other" option: the tool already has one for the user's own answer.
- Use `multiSelect` when several options can hold together, such as which scenarios to test; otherwise a single choice.
- Make each question understandable on its own, with the fact you found that raises it.
- Ask together only questions that do not depend on each other, at most 4. A question that depends on an open one waits.

After each answer, work out the next questions from what the user chose. When they leave your recommendation, follow their path: do not argue for yours again, only point out a consequence they may not have seen. Look up new facts as the path needs them.

Stop when no decision that changes the code or its tests is open. A small card may need only one or two questions; never invent more.

## Finish

Summarise what was decided in at most ten lines, including the behaviours to test. Do not write code. End with:

```
Next: ask me to implement it, in this same conversation
```

Only if the user asks to save it for another window ("salvar"), write the decisions, the behaviours to test and the relevant file paths to `.scratch/refine-<slug>.md`, never committed, and point to `/clear`, then a plain request to implement from that file, naming its path.
