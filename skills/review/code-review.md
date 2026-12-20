Two-axis review of the changes since a fixed point the user supplies:

- **Standards**: does the code conform to this repo's documented coding standards?
- **Spec**: does the code faithfully implement the originating issue / spec?

Both axes run as **parallel sub-agents** so they don't pollute each other's context, then this skill aggregates their findings. Start every sub-agent with a fresh context window.

Read the issue tracker in `docs/agents/issue-tracker.md`. If it is missing, ask the user where issues live: GitHub Issues (with `gh`) or local files under `.scratch/`.

## Process

### 1. Pin the fixed point

Whatever the user said is the fixed point (a commit SHA, branch name, tag, `main`, `HEAD~5`, etc.). If they didn't specify one, ask for it.

Then build the packet from the repository:

```sh
python3 <review.py> packet <fixed-point>
```

It checks that the fixed point resolves and the diff is non-empty (a bad ref or an empty diff fails here, exit 2, not inside two parallel sub-agents), writes the commit list and the whole diff, untracked files included, to one packet file in the git directory, where it never shows up as an untracked change, and prints its path.

The sub-agents are read-only and cannot run git, so they get this path, not the commands. Give the same path to both: neither re-derives the diff and you don't paste it twice.

#### Follow-up review

When a full review already ran in this conversation and further commits followed (fixes after a failed verify), review only what is new: add `--follow-up` to the packet command, but only when you wrote the review record in this conversation and the user named no new fixed point. The script then uses the reviewed `HEAD` as the packet's start if the record matches this fixed point, and says when it falls back to a full review. Uncommitted changes are always included.

In a follow-up, reuse the spec source named in the previous report instead of searching commit messages again. Give both sub-agents the previous report, `.maestro/review.md` at the repository root, and add to each brief: "Also report which earlier findings this change resolves and which remain." The Spec sub-agent treats requirements the earlier report found implemented as settled unless the new diff touches them.

### 2. Identify the spec source

Look for the originating spec, in this order:

1. Issue references in the commit messages (`#123`, `Closes #45`, GitLab `!67`, etc.), fetched via the workflow in the tracker doc.
2. A path the user passed as an argument.
3. A spec file under `docs/`, `specs/`, or `.scratch/` matching the branch name or feature.
4. If nothing is found, ask the user where the spec is. If they say there isn't one, the **Spec** sub-agent will skip and report "no spec available".

### 3. Identify the standards sources

Search the repo for every file that documents how code should be written. `docs/agents/standards.md` must be on the list when it exists, and its rules are cited by their IDs; so must a `## Coding standards` section in `AGENTS.md` or `CLAUDE.md`. So must ADRs under `docs/adr/` (and `src/<context>/docs/adr/` in multi-context repos) that constrain how code is written, and `CODING_STANDARDS.md` or `CONTRIBUTING.md` when either exists.

On top of whatever the repo documents, the Standards axis always carries the **smell baseline** in [smells.md](smells.md): a fixed set of Fowler code smells that applies even when a repo documents nothing. Two rules bind it:

- **The repo overrides.** A documented repo standard always wins; where it endorses something the baseline would flag, suppress the smell.
- **Always a judgement call.** Each smell is a labelled heuristic ("possible Feature Envy"), never a hard violation. Like any standard here, skip anything tooling already enforces.

#### Run the enforced standards

Run the enforced standards before starting the sub-agents, always on the whole change, so `<full-fixed-point>` is the fixed point of the full review, also in a follow-up:

```sh
python3 <review.py> standards <full-fixed-point>
```

It runs the `checks` block of `docs/agents/standards.md`, when there is one, with the starting commit in `$MAESTRO_BASE`, the change's diff in `$MAESTRO_DIFF` and the changed paths in `$MAESTRO_CHANGED`, and ends with the rule IDs the checks settle.

- **Exit 0**: every enforced rule holds. Report the passing line under Standards.
- **Exit 1**: each open check is a **hard** violation of the rule whose ID starts its `id`. Report its reason and the lines it printed under Standards, verbatim.
- **Exit 2**: the file or the call is wrong. Report the error to the user, and treat those rules as not enforced.

When the checks ran (exit 0 or 1), list the settled rule IDs it printed in the Standards brief as already enforced, so the sub-agent does not judge them again. A rule is settled by a check whose `id` is its ID, a hyphen and a name not starting with `partial`; a `partial` check reports violations but settles nothing.

### 4. Spawn both sub-agents in parallel

Issue both sub-agent calls together in one message, each with `run_in_background: false`, so their reports come back as the calls' results; then aggregate them. Never wait for a sub-agent with a wakeup, a sleep or a poll: a background start leaves the session idle long after the reports are ready.

**Standards sub-agent prompt** should include:

- The packet file path from step 1.
- The rule IDs the enforced standards settled, if any, with: "These rules were checked by command; skip them."
- The list of standards-source files you found in step 3, **plus the absolute path of the smell baseline**: `smells.md` in the directory this file was loaded from. Pass the path; don't paste the list. Only if the sub-agent cannot read files outside the repository, read it and paste it instead.
- The brief: "Report, per file/hunk where relevant, (a) every place the diff violates a documented standard: cite the standard (file + the rule); and (b) any baseline smell you spot: name it and quote the hunk. Distinguish hard violations from judgement calls: documented-standard breaches can be hard, but baseline smells are always judgement calls, and a documented repo standard overrides the baseline. Skip anything tooling enforces."

**Spec sub-agent prompt** should include:

- The packet file path from step 1.
- The path or fetched contents of the spec.
- The brief: "Report: (a) requirements the spec asked for that are missing or partial; (b) behaviour in the diff that wasn't asked for (scope creep); (c) requirements that look implemented but where the implementation looks wrong. Quote the spec line for each finding."

If the spec is missing, skip the Spec sub-agent and note this in the final report.

### 5. Aggregate

Present the two reports under `## Standards` and `## Spec` headings, verbatim or lightly cleaned. Do **not** merge or rerank findings, because the two axes are deliberately separate (see _Why two axes_).

End with a one-line summary: total findings per axis, and the worst issue _within each axis_ (if any). Don't pick a single winner across axes: that's the reranking the separation exists to prevent.

Write the aggregated report, naming the spec source it used, to `.maestro/review.md` at the repository root (create `.maestro/.gitignore` holding `*` first when it is missing, so git ignores the folder; Claude Code refuses writes under `.git`), then record the review with `python3 <review.py> record <full-fixed-point>`, which keeps the record in the git directory.

## Why two axes

A change can pass one axis and fail the other:

- Code that follows every standard but implements the wrong thing → **Standards pass, Spec fail.**
- Code that does exactly what the issue asked but breaks the project's conventions → **Spec pass, Standards fail.**

Reporting them separately stops one axis from masking the other.
