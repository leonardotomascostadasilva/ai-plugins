---
name: setup
description: Configure a repository for Maestro by writing the `## Agent skills` section of its CLAUDE.md: the issue tracker (local markdown by default, or Jira), the domain docs and the git rules. Use when a project starts with Maestro, or to switch its tracker.
disable-model-invocation: true
---

# Setup

Write or update the `## Agent skills` section of the repository's root `CLAUDE.md`. `refine`, `implement`, `review`, `pr`, `to-spec`, `to-tickets` and `wayfinder` hold no tracker details of their own: where specs, tickets and review notes go and how they are marked comes only from this section, so changing it here changes all of them. Change only that section; keep the rest of the file.

1. Read `CLAUDE.md`, `.gitignore` and `.claude/settings.json` if they exist, and say in one line what is already configured.
2. Ask, one question at a time, each with your suggestion:
   - **Tracker**: local markdown (the default) or Jira. For Jira: the project key, the issue types for a spec and a ticket, and how to reach it (the Atlassian connector, or a CLI the user names).
   - **Domain docs**: `GLOSSARY.md` at the root and ADRs in `docs/adr/`, unless the project already keeps them elsewhere.
   - **Git**: work on `feature/<feature-slug>`, pull requests to the default branch, never merged by an agent.
3. Show the section you will write and wait for approval. Then write it from the matching template below, filling in the answers.
4. Add `.scratch/` to `.gitignore`: it holds the review notes, and the local tracker. Without `.claude/settings.json`, offer to copy the plugin's [settings template](../../templates/settings.json).

To switch trackers later, run setup again: only the `### Issue tracker` part changes. Open specs and tickets stay where they are; say so, and offer to move the open ones by hand.

## Local tracker

```markdown
### Issue tracker

Local markdown under `.scratch/`, which git ignores: never stage or commit it, and never publish to another tracker.

- **Spec**: `.scratch/<feature-slug>/spec.md`, with `Status: ready-for-agent` under its title.
- **Tickets**: one file per ticket at `.scratch/<feature-slug>/issues/<NN>-<slug>.md`, numbered from `01` in dependency order, the number its id. `Status:` is `ready-for-agent` or `done`; `Blocked by:` lists the numbers it waits on; decisions and blockers for the next session go under `Notes:`.
- **Review notes**: `.scratch/<feature-slug>/review.md`.
- **Wayfinding**: the map is `.scratch/<effort>/map.md` and its tickets are files in `.scratch/<effort>/issues/` with `Type:` (the `wayfinder:<type>` label), `Status:` (`open`, `claimed` or `closed`) and `Blocked by:` lines. A resolution comment is a `## Resolution` section; closing is `Status: closed`; the frontier is the open tickets whose blockers are all closed.
```

## Jira

```markdown
### Issue tracker

Jira project `<KEY>`, reached through <the Atlassian connector | the `<cli>` CLI>.

- **Spec**: an `<Epic>` labelled `ready-for-agent`.
- **Tickets**: one `<Story>` per ticket under the epic, created in dependency order, its key its id. Ready is the `ready-for-agent` label; done is the Done status; blocking is the "is blocked by" link; decisions and blockers for the next session are comments.
- **Review notes**: `.scratch/<feature-slug>/review.md`, local and never committed.
- **Wayfinding**: the map is an `<Epic>` labelled `wayfinder:map`, its tickets labelled `wayfinder:<type>`, blocking by "is blocked by" links. A resolution is a comment; closing is the Done status; the frontier is the open tickets whose blockers are all Done.
```

## Both

```markdown
### Domain docs

Single context: `GLOSSARY.md` at the root and ADRs in `docs/adr/`.

### Git

Work on a `feature/<feature-slug>` branch, never on the default branch: create it before the first commit of a feature. Pull requests go to the default branch and are never merged by an agent.
```
