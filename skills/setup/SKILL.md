---
name: setup
description: Configure a repository for Maestro by writing the `## Agent skills` section of its CLAUDE.md: the issue tracker (local markdown by default, or Jira), the domain docs and the git rules. Use when a project starts with Maestro, or to switch its tracker.
disable-model-invocation: true
---

# Setup

Write or update the `## Agent skills` section of the repository's root `CLAUDE.md`. `to-spec`, `to-tickets`, `wayfinder` and the `maestro` agent read it. Change only that section; keep the rest of the file.

1. Read `CLAUDE.md`, `.gitignore` and `.claude/settings.json` if they exist, and say in one line what is already configured.
2. Ask, one question at a time, each with your suggestion:
   - **Tracker**: local markdown (the default) or Jira. For Jira: the project key, the issue types for a spec and a ticket, and how to reach it (the Atlassian connector, or a CLI the user names).
   - **Domain docs**: `GLOSSARY.md` at the root and ADRs in `docs/adr/`, unless the project already keeps them elsewhere.
   - **Git**: work on `feature/<feature-slug>`, pull requests to the default branch, never merged by an agent.
3. Show the section you will write and wait for approval. Then write it from the matching template below, filling in the answers.
4. With the local tracker, add `.scratch/` to `.gitignore`. Without `.claude/settings.json`, offer to copy the plugin's [settings template](../../templates/settings.json).

To switch trackers later, run setup again: only the `### Issue tracker` part changes. Open specs and tickets stay where they are; say so, and offer to move the open ones by hand.

## Local tracker

```markdown
### Issue tracker

Local markdown under `.scratch/`, which git ignores: never stage or commit it, and never publish to another tracker. One folder per feature at `.scratch/<feature-slug>/`: the spec at `spec.md`, one ticket per file at `issues/<NN>-<slug>.md` with `Status:` and `Blocked by:` lines. A wayfinder map is `.scratch/<effort>/map.md` with its tickets in `issues/`, each with a `Type:` line; a resolution is a `## Resolution` section and closing is `Status: closed`.
```

## Jira

```markdown
### Issue tracker

Jira project `<KEY>`, reached through <the Atlassian connector | the `<cli>` CLI>. A spec is a `<Epic>`; each ticket is a `<Story>` under it, blocking expressed with "is blocked by" links. `ready-for-agent` is the label for work an agent may take; `done` is the Done status. A wayfinder map is a `<Epic>` labelled `wayfinder:map`, its tickets labelled `wayfinder:<type>`, a resolution a comment.
```

## Both

```markdown
### Domain docs

Single context: `GLOSSARY.md` at the root and ADRs in `docs/adr/`.

### Git

Work on a `feature/<feature-slug>` branch, never on the default branch: create it before the first commit of a feature. Pull requests go to the default branch and are never merged by an agent.
```
