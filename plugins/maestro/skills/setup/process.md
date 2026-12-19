# Setup

Scaffold the per-repo configuration that the engineering skills assume:

- **Issue tracker**: where issues live (GitHub by default; local markdown is also supported out of the box)
- **Triage labels**: the strings used for the five canonical triage roles
- **Domain docs**: where `GLOSSARY.md` and ADRs live, and the consumer rules for reading them
- **Coding standards**: the numbered rules the review's Standards axis cites
- **Guard rails**: no commit on the default branch and no secret in git, enforced by git, the remote and Claude's permissions

This is a prompt-driven skill, not a deterministic script. Explore, present what you found, confirm with the user, then write.

## Target layout

```
/
├── AGENTS.md        ← `## Agent skills` block + `## Coding standards` section
├── CLAUDE.md        ← only `@AGENTS.md`
├── CHANGELOG.md     ← if the repo keeps one
└── docs/
    ├── adr/         ← ADRs, `NNNN-slug.md`
    └── agents/      ← issue-tracker.md, domain.md, triage-labels.md
```

`AGENTS.md` is the single source both Claude Code and Codex read; `CLAUDE.md` only imports it. Standards live in that one section, not in per-stage files.

## Process

### 1. Explore

Look at the current repo to understand its starting state. Read whatever exists; don't assume:

- `git remote -v` and `.git/config`: is this a GitHub repo? Which one?
- `AGENTS.md` and `CLAUDE.md` at the repo root: does either exist? Is there already an `## Agent skills` or `## Coding standards` section in either? Is `CLAUDE.md` already just `@AGENTS.md`?
- `GLOSSARY.md` and `GLOSSARY-MAP.md` at the repo root, and the legacy `CONTEXT.md` / `CONTEXT-MAP.md`. If a legacy file exists and is a glossary of domain terms (not, say, the agent context file `CLAUDE.md` links to), offer to `git mv` it to its `GLOSSARY` name and rewrite those names in `docs/agents/domain.md`.
- `docs/adr/` and any `src/*/docs/adr/` directories, and decision records sitting elsewhere in the repo (for example directly under `docs/`); context-scoped `src/<context>/docs/adr/` records stay where they are. Note every reference to stray ADRs (other ADRs, `CHANGELOG.md`, `AGENTS.md`/`CLAUDE.md`, code comments).
- Standards evidence: `CONTRIBUTING.md`, `CODING_STANDARDS.md`, `CHANGELOG.md`, linter and formatter configs (what tooling already enforces), and ADRs that constrain how code is written
- `docs/agents/`: does this skill's prior output already exist?
- `.scratch/`: a sign that a local-markdown issue tracker convention is already in use
- Guard rails already in place: `core.hooksPath` and `.git/hooks/pre-commit`, a `pre-commit` or Husky config, the `.gitignore` entries for `.env` and `appsettings.*.Local.json`, `permissions.deny` in `.claude/settings.json`, and the default branch's protection (`gh api "repos/{owner}/{repo}/rulesets"`, or `glab api "projects/:id/protected_branches"`). Note any secret file that git already tracks.
- Is the `triage` skill installed? (a `triage` skill folder alongside this one, or `triage` in your available skills.) This decides whether Section B runs at all.
- [Bounded contexts](https://martinfowler.com/bliki/BoundedContext.html), in the DDD sense. Almost every repo has just one.

### 2. Present findings and ask

Summarise what's present and what's missing. Then take the sections in order. One section, one answer, then the next.

Lead each section with the recommended answer so the user can accept it in a word. Give a one-line explainer only when the choice genuinely branches; skip the section entirely when exploration already settled it (Section B when `triage` isn't installed, Section C when there's only one bounded context).

**Section A: Issue tracker.**

> Explainer: The "issue tracker" is where issues live for this repo. Skills like `tasks`, `triage`, and `refine` read from and write to it. They need to know whether to call `gh issue create`, write a markdown file under `.scratch/`, or follow some other workflow you describe. Pick the place you actually track work for this repo.

Default posture: these skills were designed for GitHub. If a `git remote` points at GitHub, propose that. If a `git remote` points at GitLab (`gitlab.com` or a self-hosted host), propose GitLab. Otherwise (or if the user prefers), offer:

- **GitHub**: issues live in the repo's GitHub Issues (uses the `gh` CLI)
- **GitLab**: issues live in the repo's GitLab Issues (uses the [`glab`](https://gitlab.com/gitlab-org/cli) CLI)
- **Local markdown**: issues live as files under `.scratch/<feature>/` in this repo (good for solo projects or repos without a remote)
- **Other** (Jira, Linear, etc.): ask the user to describe the workflow in one paragraph; the skill will record it as freeform prose

Record the choice in `docs/agents/issue-tracker.md`. The GitHub and GitLab templates carry a "PRs as a request surface" flag, defaulted **off**. Leave it off: a user who wants external PRs in the triage queue can flip the flag in the file later.

A GitHub or GitLab tracker needs a reachable repo. When the user picks one and no `git remote` points at that host, get the repo URL from them and wire it up (`git init` if needed, `git remote add origin <url>`) before going further. Done when `gh repo view` / `glab repo view` prints the project from inside this directory; if it can't, stop and tell the user what's missing.

**Section B: Triage label vocabulary.** Skip this section entirely if the `triage` skill isn't installed (exploration told you), since an uninstalled skill needs no labels.

If it is installed, ask exactly one question:

> Do you want to keep the default triage labels? (recommended: **yes**)

The defaults are the five canonical roles, each label string equal to its name: `needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`. On **yes**, write them as-is. Only if the user says no, usually because their tracker already uses other names (e.g. `bug:triage` for `needs-triage`), collect the overrides so `triage` applies existing labels instead of creating duplicates.

**Section C: Domain docs.** Default to **single-context** (one `GLOSSARY.md` + `docs/adr/` at the repo root). This fits almost every repo; write it without asking.

Offer **multi-context** (a root `GLOSSARY-MAP.md` pointing to per-context `GLOSSARY.md` files) only when exploration found several bounded contexts. Then confirm which layout they want.

**Section D: ADR location.** Skip it when no stray ADRs were found. Otherwise list them with their proposed names and ask one question:

> Move these ADRs into `docs/adr/`? (recommended: **yes**)

Number them after the highest existing number in `docs/adr/`, keeping their current order, and plan to rewrite every reference found during exploration to the new paths.

**Section E: Coding standards.** Skip it when `AGENTS.md` or `CLAUDE.md` already has a `## Coding standards` section the user wants to keep. Otherwise draft rules from the standards evidence, following [coding-standards.md](./coding-standards.md), write them in the language the repo's docs already use, and ask one question:

> Keep these N drafted rules? (recommended: **yes**, or name the ones to change)

Detailed edits happen on the draft in step 3. With the rules, draft the checks for the ones a command can decide (see [coding-standards.md](./coding-standards.md#enforce-what-a-command-can-check)).

**Section F: Guard rails.** Skip the layers already in place. Otherwise propose the rest of [guard-rails.md](./guard-rails.md) and ask one question:

> Add the guard rails: a pre-commit hook against commits on the default branch and staged secrets, the `.gitignore` entries and Claude's deny rules? (recommended: **yes**)

When the repository has an existing hook manager (Husky, `pre-commit`, lefthook), add the same checks there instead of `core.hooksPath`. When `.git/hooks/pre-commit` exists, merge its checks into `.githooks/pre-commit`, because `core.hooksPath` turns it off. When exploration found a tracked secret file, tell the user: untracking it does not remove it from history, so the secret must be rotated. Ask separately about branch protection, because it changes the remote project:

> Protect the default branch on GitHub/GitLab, so it only changes through pull requests? (recommended: **yes**)

### 3. Confirm and edit

Show the user a draft of:

- The `## Agent skills` block and the `## Coding standards` section for `AGENTS.md`, and the `CLAUDE.md` change (see step 4)
- `docs/agents/standards.md`, with a `checks` block for the rules a command can decide, when Section E ran
- The ADR moves and the reference rewrites, when Section D ran
- The guard-rail files and the exact branch-protection command, when Section F ran
- The contents of `docs/agents/issue-tracker.md`, `docs/agents/domain.md`, and `docs/agents/triage-labels.md` (the last only when `triage` is installed)

Let them edit before writing.

### 4. Write

**Arrange the agent files** into the target layout:

- Neither exists: create `AGENTS.md`, and `CLAUDE.md` containing only `@AGENTS.md`.
- Only `AGENTS.md`: create `CLAUDE.md` containing only `@AGENTS.md`.
- `CLAUDE.md` is only `@AGENTS.md` but `AGENTS.md` is missing: create `AGENTS.md`.
- `CLAUDE.md` has content of its own: propose moving that content into `AGENTS.md` (merging with any already there) and reducing `CLAUDE.md` to `@AGENTS.md`. Show the result before writing. If the user declines, write the blocks into `CLAUDE.md` instead and leave both files as they are.

If an `## Agent skills` block or `## Coding standards` section already exists, update it in-place rather than appending a duplicate. Don't overwrite user edits to the surrounding sections. Place `## Coding standards` after `## Agent skills`.

The block:

```markdown
## Agent skills

### Issue tracker

[one-line summary of where issues are tracked]. See `docs/agents/issue-tracker.md`.

### Triage labels

[one-line summary of the label vocabulary]. See `docs/agents/triage-labels.md`.

### Domain docs

[one-line summary of layout: "single-context" or "multi-context"]. See `docs/agents/domain.md`.
```

On GitLab, end the `### Issue tracker` summary with: "Write merge request (MR) descriptions with the `pr` skill."

Include the `### Triage labels` sub-block, and write `docs/agents/triage-labels.md`, only when `triage` is installed and Section B ran. When it isn't, both are omitted.

When Section B ran on GitHub or GitLab, create each configured label the tracker lacks (`gh label create` / `glab label create`).

Then write the docs files using the seed templates in this skill folder as a starting point:

- [issue-tracker-github.md](./issue-tracker-github.md): GitHub issue tracker
- [issue-tracker-gitlab.md](./issue-tracker-gitlab.md): GitLab issue tracker
- [issue-tracker-local.md](./issue-tracker-local.md): local-markdown issue tracker
- [triage-labels.md](./triage-labels.md): label mapping (only if `triage` is installed)
- [domain.md](./domain.md): domain doc consumer rules + layout
- [coding-standards.md](./coding-standards.md): the `## Coding standards` section of `AGENTS.md`

For "other" issue trackers, write `docs/agents/issue-tracker.md` from scratch using the user's description.

When Section D ran, move the ADRs with `git mv` and rewrite the references to their new paths.

When Section F ran, write the guard-rail files from [guard-rails.md](./guard-rails.md), run `git config core.hooksPath .githooks`, and add that command to the setup steps in `AGENTS.md`. Done when the hook refuses the default branch: on it, `sh .githooks/pre-commit` exits 1 with the reason. Run the branch-protection command only if the user approved it, then show its result.

### 5. Done

Tell the user the setup is complete and show the resulting layout. Mention they can edit `docs/agents/*.md` and the `## Coding standards` section directly later, adding a rule whenever the same fix is requested twice; re-running this skill is only necessary if they want to switch issue trackers or restart from scratch.
