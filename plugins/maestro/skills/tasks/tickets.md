# Tickets

## Where cards go

Read `docs/agents/issue-tracker.md` for the repository's tracker commands. When it is missing, suggest running [setup](../setup/SKILL.md) and fall back to local files.

- **Issue tracker** (GitHub, Linear, Jira and others): one issue per ticket in dependency order, so blockers have real ids. Use native blocking links where the tracker has them, otherwise a **Blocked by** section. Make each ticket a sub-issue of the source issue when there is one. Apply `ready-for-agent` unless the repository says otherwise.
- **No tracker configured**: one file per ticket at `.scratch/<feature-slug>/issues/<NN>-<slug>.md`, numbered from `01` with blockers first. Never one combined file.

Ask before publishing to a shared tracker.

## Issue template

```markdown
## Parent

<parent title and reference, when there is one>

## What to build

<end-to-end behaviour from the user's perspective, not a layer-by-layer list>

## Acceptance criteria

- [ ] <observable criterion>

## Verification

<command or interaction that proves the criteria>

## Blocked by

- <ticket reference>, or "None (can start immediately)". Omit when set as native links.
```

## Local template

```markdown
# <NN>: <Ticket title>

**What to build:** <end-to-end behaviour>

**Blocked by:** <numbers and titles>, or "None (can start immediately)"

**Status:** ready-for-agent

- [ ] <observable criterion>
```

## Wide refactors

One mechanical change that breaks many call sites at once cannot land as a green vertical slice. Expand first: add the new form beside the old. Migrate call sites in batches, one ticket each, blocked by the expand. Contract last: remove the old form in a ticket blocked by every batch.

Avoid file paths and code snippets in tickets; they go stale. Keep a snippet only when it encodes a decision more precisely than prose, such as a schema or state machine from a prototype.
