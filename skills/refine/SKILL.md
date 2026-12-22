---
name: refine
description: Grill the user relentlessly about a card or feature with clickable questions, until every branch of the decision tree is settled. Use before implementing, in English or Portuguese ("refinar", "refinamento", "refine isso", "quero uma feature").
---

Interview the user **relentlessly** about the card or request until you reach a shared understanding of it. Talk in the language they wrote in.

If they give a card number, read the card first; if you cannot reach it, ask them to paste it. Then read only the code it touches. Work in this conversation, without subagents.

**Facts are yours to find; decisions are the user's.** Never ask what the card, the code or the docs can answer, and never decide for the user.

## The tree

Map the request as a **design tree**: every decision branches into the decisions that hang off it. Work it in rounds. The **frontier** is every decision whose prerequisites are settled: ask all of it, then use the answers to settle branches, open new ones and find the next frontier. Follow each branch to its end, including failures, edge cases, permissions, data and existing behaviour that the change affects.

**You are done only when the frontier is empty: every branch visited, every fact looked up, nothing silently assumed.** Do not stop because you have asked a lot, because the main path is clear, or because you could pick a sensible default: a default you would pick is a question with a recommendation. The tree sets the number of questions, so there is no limit, and no padding either: skip whatever changes neither the code nor its tests.

## Asking

Ask every question with the `AskUserQuestion` tool, never as a list in the chat (only if the tool is unavailable, ask in text, one question at a time):

- Give each question 2 to 4 real alternatives, each with one line on what choosing it means. Put the one you recommend first, marked "(Recommended)" in the user's language. Do not add an "Other" option: the tool already has one for the user's own answer.
- Use `multiSelect` when several options can hold together, such as which scenarios to test; otherwise a single choice.
- Make each question understandable on its own, with the fact you found that raises it.
- Ask together only questions that do not depend on each other. The tool takes at most 4 per call: with a larger frontier, ask the rest in the next call. A question that depends on an open one waits.

When they leave your recommendation, follow their path: do not argue for yours again, only point out a consequence they may not have seen. Look up new facts as the path needs them.

## Finish

Before finishing, walk the tree once more for a branch you skipped or an assumption you made without asking; if you find one, ask it. If the user ends the interview early, stop, and list what is still open in the summary.

Summarise every decision, one short line each, and the behaviours to test. Do not write code. End with this, in the user's language:

```
Next: ask me to implement it, in this same conversation,
      or to save what we decided, to continue in another window
```

Only if the user asks to save it ("salvar"), write the decisions, the behaviours to test and the relevant file paths to `.scratch/refine-<slug>.md`, never committed, and point to `/clear`, then a plain request to implement from that file, naming its path.
