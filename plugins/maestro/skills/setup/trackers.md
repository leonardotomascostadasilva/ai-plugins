# Setup files

Write these into the consumer repository. Edit `CLAUDE.md` if it exists, otherwise `AGENTS.md`; if neither exists, ask which to create. Follow symlinks.

## Agent block

```markdown
## Maestro

- **Issue tracker**: <one-line summary>. See `docs/agents/issue-tracker.md`.
- **Domain docs**: <single-context or multi-context>. See `docs/agents/domain.md`.
```

## `docs/agents/issue-tracker.md`

Start from the matching template and keep only what applies.

### GitHub

```markdown
# Issue tracker: GitHub

Use the `gh` CLI inside the clone. File issues only into this repository; before the first create, confirm `gh repo view --json nameWithOwner` names it, since a fork can default to its parent.

- **Create**: `gh issue create --title "..." --body "..."`, heredoc for long bodies.
- **Read**: `gh issue view <n> --json number,title,body,labels,comments`.
- **Sub-issue**: `gh issue create --parent <parent>` or `gh issue edit <parent> --add-sub-issue <child>`. Without sub-issues, start the child body with `Part of #<parent>`.
- **Blocking**: native dependencies, `gh issue edit <child> --add-blocked-by <blocker>`. Without them, a `Blocked by: #<n>` line at the top. Open blockers: `gh api repos/<owner>/<repo>/issues/<n> --jq .issue_dependencies_summary.blocked_by`.
- **Comment, label, close**: `gh issue comment`, `gh issue edit --add-label`, then `gh issue close` after the explanation comment.

## Wayfinder

- **Map**: one issue labelled `wayfinder:map`; tickets are its sub-issues labelled `wayfinder:<type>`.
- **Frontier**: open sub-issues with no assignee and no open blocker, in map order.
- **Claim**: `gh issue edit <n> --add-assignee @me` before any work.
- **Resolve**: comment the answer, close, add a gist and link under the map's `## Decisions so far`.
```

### GitLab

Same shape with the `glab` CLI: `glab issue create`, `glab issue view`, native issue links of type `blocks`, and merge requests instead of pull requests.

### Local markdown

```markdown
# Issue tracker: local markdown

Issues live in `.scratch/<feature-slug>/`: the spec at `spec.md` and one file per ticket at `issues/<NN>-<slug>.md`, never one combined file. A `Status:` line near the top records the state; conversation goes under `## Comments` at the bottom.

## Wayfinder

- **Map**: `.scratch/<effort>/map.md`; tickets at `.scratch/<effort>/issues/<NN>-<slug>.md` with a `Type:` line.
- **Blocking**: a `Blocked by: NN, NN` line; unblocked when every listed file is resolved.
- **Frontier**: open, unblocked, unclaimed files, first by number.
- **Claim**: set `Status: claimed` before any work.
- **Resolve**: append `## Answer`, set `Status: resolved`, add a gist and link under the map's `## Decisions so far`.
```

### Other trackers

Write the user's paragraph as prose, covering create, read, children, blocking, comment and close.

## `docs/agents/domain.md`

```markdown
# Domain docs

Layout: <single-context: `GLOSSARY.md` and `docs/adr/` at the root | multi-context: `GLOSSARY-MAP.md` at the root pointing to each context's `GLOSSARY.md` and `docs/adr/`>.

Read the glossary before naming things in specs, tickets, tests and code. Respect ADRs in the area you touch. Create files only when there is something to write.
```
