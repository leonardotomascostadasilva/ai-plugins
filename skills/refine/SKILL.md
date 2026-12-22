---
name: refine
description: Grill the user relentlessly about a card, feature, plan or idea. Use when the user wants to refine something before implementing it or to stress-test their thinking, or uses any 'grill' or 'refine' trigger phrase, in English or Portuguese ("refinar", "refinamento", "refine isso", "quero uma feature").
---

Interview the user relentlessly until you reach a shared understanding. Map this as a **design tree**: every decision branches into the decisions that hang off it. Talk in the language they wrote in.

Work the tree in **rounds**. The **frontier** is every decision whose prerequisites are already settled: the questions you can ask _now_ without guessing at answers you haven't heard yet. Ask the whole frontier in one round, then wait for the user's answers before the next.

Each round reshapes the tree: settled decisions push the frontier outward and unblock the questions that depended on them. Recompute the frontier and ask the next round. A question whose answer depends on another question still open in this round belongs to a _later_ round, not this one.

Finding _facts_ is your job, never the user's: look up the card, the code and the docs yourself, in this conversation, without subagents. Ask for a card only if you cannot reach it. The _decisions_ are the user's: put each to them and wait. A sensible default is still their decision: ask it, with the default as your recommendation.

## Asking

Ask every question with the `AskUserQuestion` tool, never as text in the chat:

- 2 to 4 real alternatives, each with one line on what choosing it means. Your recommendation comes first, marked "(Recommended)" in the user's language. Do not add an "Other" option: the tool already has one.
- `multiSelect` when several options can hold together; otherwise a single choice.
- Each question makes sense on its own, with the fact that raises it.
- The tool takes 4 questions per call. When the frontier is larger, call it again until the whole frontier is asked.

If the tool is unavailable, ask the frontier as a numbered list in the chat, each question with your recommended answer.

When the user leaves your recommendation, follow their path; do not argue for yours again.

## Done

The session is done when the frontier is empty: every branch of the design tree visited, every fact looked up, nothing left silently assumed. Having asked a lot, or having the main path clear, is not done. Only the user can end it earlier; then list what is still open.

Summarise every decision, one short line each, and the behaviours to test. Do not write code or act on it until the user confirms you have reached a shared understanding: asking you to implement or to save is that confirmation. End with this, in the user's language:

```
Next: ask me to implement it, in this same conversation,
      or to save what we decided, to continue in another window
```

If they ask to save it ("salvar"), write the decisions, the behaviours to test and the relevant file paths to `.scratch/refine-<slug>.md`, never committed, and point to `/clear`, then a plain request to implement from that file, naming its path.
