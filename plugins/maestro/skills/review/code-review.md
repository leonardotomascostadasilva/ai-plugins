Two-axis review of the changes since a fixed point the user supplies:

- **Standards**: does the code conform to this repo's documented coding standards?
- **Spec**: does the code faithfully implement the originating issue / spec?

Both axes run as **parallel sub-agents** so they don't pollute each other's context, then this skill aggregates their findings. Start every sub-agent with a fresh context window.

Read the issue tracker in `docs/agents/issue-tracker.md`. If it is missing, tell the user to run `/maestro:setup`.

## Process

### 1. Pin the fixed point

Whatever the user said is the fixed point (a commit SHA, branch name, tag, `main`, `HEAD~5`, etc.). If they didn't specify one, ask for it.

The diff is `git diff --merge-base <fixed-point>` plus the untracked files (`git ls-files --others --exclude-standard`). List the commits with `git log <fixed-point>..HEAD --oneline`.

Before going further, confirm the fixed point resolves (`git rev-parse <fixed-point>`) and the diff is non-empty. A bad ref or empty diff should fail here, not inside two parallel sub-agents.

Then write the commit list and the whole diff, untracked files included, to one packet file inside the git directory, where it never shows up as an untracked change:

```sh
DIFF="$(git rev-parse --path-format=absolute --git-path maestro-review.diff)"
( cd "$(git rev-parse --show-toplevel)"
  git log --oneline <fixed-point>..HEAD
  git diff --merge-base <fixed-point>
  git ls-files -z --others --exclude-standard | xargs -0 -r -n1 git diff --no-index -- /dev/null
) > "$DIFF"; true
```

Run it from the repository root (the subshell does this) so untracked files outside the current directory are included and paths stay root-relative.

The sub-agents are read-only and cannot run git, so they get this path, not the commands. Compute it once and give the same path to both: neither re-derives the diff and you don't paste it twice.

#### Follow-up review

When a full review already ran in this conversation and further commits followed (fixes after a failed verify), review only what is new. `$(git rev-parse --git-path maestro-reviewed)` holds two SHAs: the full review's fixed point and the reviewed `HEAD`. Run a follow-up only when you wrote that record in this conversation, its first SHA equals `git rev-parse <fixed-point>` for the current work, and its second is an ancestor of `HEAD` (`git merge-base --is-ancestor`). Then use the second SHA as the fixed point for the packet. Otherwise, or when the user names a fixed point, run a full review. Uncommitted changes are always included, because `git diff --merge-base` compares against the working tree.

In a follow-up, reuse the spec source named in the previous report instead of searching commit messages again. Give both sub-agents the previous report, `$(git rev-parse --path-format=absolute --git-path maestro-review.md)`, and add to each brief: "Also report which earlier findings this change resolves and which remain." The Spec sub-agent treats requirements the earlier report found implemented as settled unless the new diff touches them.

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

When `docs/agents/standards.md` has a `checks` block, run its checks with `check.sh`, at the path the review skill gives, before starting the sub-agents. They always judge the whole change, so `<full-fixed-point>` is the fixed point of the full review, also in a follow-up, where the packet covers only the new commits. Run it as one command, since it does not rely on step 1's variables:

```sh
ROOT="$(git rev-parse --show-toplevel)"
BASE="$(git rev-parse <full-fixed-point>)"
STD_DIFF="$(git rev-parse --path-format=absolute --git-path maestro-standards.diff)"
CHANGED="$(git rev-parse --path-format=absolute --git-path maestro-standards.changed)"
( cd "$ROOT"
  git diff --merge-base <full-fixed-point>
  git ls-files -z --others --exclude-standard | xargs -0 -r -n1 git diff --no-index -- /dev/null
) > "$STD_DIFF"
( cd "$ROOT"
  git -c core.quotePath=false diff --name-only --diff-filter=d --merge-base <full-fixed-point>
  git -c core.quotePath=false ls-files --others --exclude-standard
) > "$CHANGED"
MAESTRO_BASE="$BASE" MAESTRO_DIFF="$STD_DIFF" MAESTRO_CHANGED="$CHANGED" bash <check.sh> "$ROOT/docs/agents/standards.md"
```

- **Exit 0**: every enforced rule holds. Report the passing line under Standards.
- **Exit 1**: each open check is a **hard** violation of the rule whose ID starts its `id`. Report its reason and the lines it printed under Standards, verbatim.
- **Exit 3**: the checks are not approved in this clone. Tell the user, and treat those rules as not enforced.
- **Exit 2**: the file or the call is wrong. Report the error to the user, and treat those rules as not enforced.

When the checks ran (exit 0 or 1), a rule is settled if it has a check whose `id` is its ID, a hyphen and a name not starting with `partial`: list those rule IDs in the Standards brief as already enforced, so the sub-agent does not judge them again. A `partial` check reports violations but settles nothing.

### 4. Spawn both sub-agents in parallel

Issue both sub-agent calls together, in the foreground, and aggregate the reports they return.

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

Write the aggregated report, naming the spec source it used, to `$(git rev-parse --git-path maestro-review.md)`. Write `<full review's fixed-point SHA> <reviewed HEAD SHA>` to `$(git rev-parse --git-path maestro-reviewed)`; a follow-up keeps the first SHA and updates the second. These files live in the git directory, never in the working tree.

## Why two axes

A change can pass one axis and fail the other:

- Code that follows every standard but implements the wrong thing → **Standards pass, Spec fail.**
- Code that does exactly what the issue asked but breaks the project's conventions → **Spec pass, Standards fail.**

Reporting them separately stops one axis from masking the other.
