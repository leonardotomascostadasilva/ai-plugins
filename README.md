# Maestro

A Claude Code plugin that takes a feature from a vague request to a pull request in four stages: **refine**, **implement**, **code review** and **pr**. Each stage runs in its own conversation, with `/clear` in between, so no conversation carries more context than one stage needs. The spec and the tickets live on your issue tracker, so clearing loses nothing. Refine explores, validates and drafts tickets with parallel subagents, and implement runs independent tickets in parallel, both on their own. Requests work in English or Portuguese.

Tests are written test-first, and C# tests follow fixed house conventions.

## Quick start

1. Install the plugin in Claude Code:

   ```
   /plugin marketplace add leonardotomascostadasilva/ai-plugins
   /plugin install maestro@maestro
   ```

2. In each project, add an `## Agent skills` section to `CLAUDE.md` (see [Project configuration](#project-configuration)) and, with the local tracker, add `.scratch/` to `.gitignore`.
3. Optionally copy this repository's [`.claude/settings.json`](.claude/settings.json) into the project (see [Permissions](#permissions)).
4. Pick the model with `/model` (see [Models](#models)) and start with `/maestro:refine <what you want>`.

## The flow

| Stage | Type | What happens |
| --- | --- | --- |
| Refine | `/maestro:refine` | First, parallel subagents find the facts the request needs: `Explore` for the codebase, `research` for docs and APIs. Then, by size, either a relentless interview that also keeps the glossary and ADRs (grilling with docs), or a wayfinder map of decision tickets for work too big for one session. A validator re-checks the facts while the interview runs, a subagent reviews the spec against the code, and one subagent per ticket drafts the tickets. It ends with a spec and tracer-bullet tickets with their blocking edges, each approved by you before it is saved, and names the tickets that can run in parallel. |
| Implement | `/maestro:implement` | Red → green, one test at a time, with the C# test conventions; failing tests or builds are fixed until the suite passes; then a commit and the ticket marked done. When two or more ready tickets do not block one another, it runs up to three at once on its own, each in a subagent on its own git worktree, merged back and tested together, and starts another wave if that unblocks two or more. Otherwise it works one ticket, the next ready one unless you name it. Say *one at a time* (or *um de cada vez*) to turn parallel off. |
| Code review | `/code-review --fix` | Claude Code's own review, on the whole branch once every ticket is done. Its fixes are left in the working tree for `pr` to commit. |
| PR | `/maestro:pr` | The code-review fixes committed, the branch pushed and a pull request opened to the default branch, its body filled from your template. Never merged. |

Every Maestro skill ends with three lines, `Done:`, `Next:` and `Open:`: what it left, the next stage to type, and anything waiting on you.

### Models

No skill fixes its model: each stage runs on the model you chose for the session, and `/model` switches it between stages (the choice survives `/clear`). The suggestion, to spend where the thinking is:

- **Opus** for `refine`: the interview, the spec and the tickets are where a mistake costs most.
- **Sonnet**, or another cheaper model, for `implement`, `/code-review` and `pr`. With a well-refined spec and tickets, what to build is already settled, and the tokens go down.

`refine` ends by suggesting the switch to Sonnet; ignore it to stay on your model.

### The agent

To be led instead of typing each stage, start the session with the agent:

```bash
claude --agent maestro:flow
```

or set `"agent": "maestro:flow"` in the project's `.claude/settings.json`. It reads the tracker, calls the skill for the stage the feature is at (code review and pr together), and then asks you to `/clear` and say *continue*. Its prompt is the session's system prompt, so it survives `/clear`.

### Parallel work

Parallel work is automatic: no trigger word is needed, in English or Portuguese. It uses Claude Code subagents, which a skill can start by itself.

- **Refine** sends every fact question (code, docs, APIs) to its own background subagent with a fresh context, at most five at a time, so the interview only asks you for decisions. A validator subagent then re-checks the brief against its sources while the interview starts. Once the spec is drafted, a subagent reviews it against the codebase; once you approve the breakdown, one subagent per ticket drafts its text and the areas it will change, and tickets that would edit the same files get a blocking edge so implement never runs them together. The lead publishes the tickets in dependency order. Wayfinder's research tickets run in parallel the same way.
- **Implement** runs the ready tickets that do not block one another in parallel, up to three per wave. Each subagent works in its own git worktree; the lead reads the tracker for them, merges their branches one at a time and marks the tickets done. If the wave unblocks two or more tickets, the next wave starts in the same conversation; a single ready ticket waits for a fresh one.
- **Inside a Claude Code project**, you can instead ask the project to start one thread per independent ticket, each running `/maestro:implement <ticket>`. A thread starts from a fresh clone, so a local `.scratch/` tracker is not there: use a tracker the threads can reach, such as Jira.

### Why one stage per conversation

A fresh context per stage keeps the tokens down, and the model split keeps the cost down. In a .NET test project (an abstract cron worker library, four tickets), implementing the tickets cost $3.36 on Opus and $0.85 on Sonnet, and the whole flow used 6.1M tokens and $4.84 all on Opus, against 3.5M tokens and $2.51 with implement on Sonnet. A review on Opus found and fixed three bugs in the Sonnet code.

## What is inside

Only three skills exist: `refine`, `implement` and `pr`, plus Claude Code's own `/code-review`. Everything else is a file inside one of them, read only by that skill: none of them is a skill, so neither you nor the model can call one on its own. To continue a wayfinder map, give its name or link to `refine`.

| File | Read by | Purpose |
| --- | --- | --- |
| `refine/grilling.md` | refine, wayfinder | The interview: one question at a time, each with a recommended answer. |
| `refine/domain-modeling.md` | refine, wayfinder | Keeps `GLOSSARY.md` and the ADRs as decisions settle (with `ADR-FORMAT.md` and `GLOSSARY-FORMAT.md`). |
| `refine/to-spec.md` | refine | Turns the conversation into a spec. |
| `refine/to-tickets.md` | refine | Splits the spec into tracer-bullet tickets with blocking edges. |
| `refine/wayfinder.md` | refine | Maps work too big for one session as decision tickets. |
| `refine/research.md` | refine, wayfinder | Investigates a question against primary sources and saves the findings as a Markdown file. |
| `refine/prototype.md` | wayfinder | A throwaway C# console app that answers one design question. |
| `implement/tdd.md` | implement | Red → green, one vertical slice at a time (with `tests.md` and `mocking.md`). |
| `implement/codebase-design.md` | tdd | Vocabulary for deep modules, interfaces and seams (with `DEEPENING.md` and `DESIGN-IT-TWICE.md`). |
| `implement/csharp-tests.md` | implement, in C# | One test class per production class, setup inside each test, `//Arrange` `//Act` `//Assert`, `Method_Scenario_Result` names, xUnit, NSubstitute and `FakeTimeProvider`. |

## Project configuration

Every skill reads the project's `CLAUDE.md`. The skills hold no tracker details of their own: paths, statuses, blocking and where the PR link goes all come from its `### Issue tracker` section, so moving from local files to Jira means replacing only that section. Without it, the skills stop and ask for it.

Start the section with `## Agent skills`, then pick one tracker.

**Local tracker** (the usual choice; nothing is committed):

```markdown
### Issue tracker

Local markdown under `.scratch/`, which git ignores: never stage or commit it, and never publish to another tracker.

- **Spec**: `.scratch/<feature-slug>/spec.md`, with `Status: ready-for-agent` under its title.
- **Tickets**: one file per ticket at `.scratch/<feature-slug>/issues/<NN>-<slug>.md`, numbered from `01` in dependency order, the number its id. `Status:` is `ready-for-agent` or `done`; `Blocked by:` lists the numbers it waits on; decisions and blockers for the next session go under `Notes:`.
- **PR link**: a `PR: <url>` line under the spec's `Status:`.
- **Wayfinding**: the map is `.scratch/<effort>/map.md` and its tickets are files in `.scratch/<effort>/issues/` with `Type:` (the `wayfinder:<type>` label), `Status:` (`open`, `claimed` or `closed`) and `Blocked by:` lines. A resolution comment is a `## Resolution` section; closing is `Status: closed`; the frontier is the open tickets whose blockers are all closed.
```

**Jira** (fill in the placeholders):

```markdown
### Issue tracker

Jira project `<KEY>`, reached through <the Atlassian connector | the `<cli>` CLI>.

- **Spec**: an `<Epic>` labelled `ready-for-agent`.
- **Tickets**: one `<Story>` per ticket under the epic, created in dependency order, its key its id. Ready is the `ready-for-agent` label; done is the Done status; blocking is the "is blocked by" link; decisions and blockers for the next session are comments.
- **PR link**: a comment `PR: <url>` on the epic.
- **Wayfinding**: the map is an `<Epic>` labelled `wayfinder:map`, its tickets labelled `wayfinder:<type>`, blocking by "is blocked by" links. A resolution is a comment; closing is the Done status; the frontier is the open tickets whose blockers are all Done.
```

Then, for either tracker:

```markdown
### Domain docs

Single context: `GLOSSARY.md` at the root and ADRs in `docs/adr/`.

### Git

Work on a `feature/<feature-slug>` branch, never on the default branch: create it before the first commit of a feature. Pull requests go to the default branch and are never merged by an agent.

### Pull requests

Template: `.github/pull_request_template.md`. Title: `<ticket key or feature>: <summary>`. Open as draft.
```

The `### Pull requests` section is optional. Without it, `pr` uses the repository's pull request template, and without one, a Summary, Tickets and Testing body.

With the local tracker, add `.scratch/` to `.gitignore`.

## Permissions

A plugin cannot ship permission rules, so each project keeps its own `.claude/settings.json`. This repository's [`.claude/settings.json`](.claude/settings.json) is a starting point to copy and adjust:

- It allows read-only git commands.
- It denies pushes to `main` or `master`, force pushes, `--no-verify`, `commit -n` and changing `core.hooksPath`.
- It blocks reading `.env`, keys and `secrets/`.

To also confine Bash to the project and let the network reach only listed domains, add a `sandbox` block; sandboxed commands then run without a prompt. Adjust the domains to the project's registries (for .NET, `api.nuget.org`). On Linux the sandbox needs `bubblewrap` and `socat`; without them Claude Code warns and runs unsandboxed.

```json
"sandbox": {
  "enabled": true,
  "autoAllowBashIfSandboxed": true,
  "filesystem": {
    "denyRead": ["./.env", "./.env.*", "~/.ssh", "~/.aws"]
  },
  "network": {
    "allowedDomains": ["github.com", "api.github.com", "api.nuget.org"]
  }
}
```

A permission rule cannot tell which branch is checked out, so keeping commits off the default branch is the `### Git` rule in the project's `CLAUDE.md`.

## Where the skills come from

`refine`, `implement`, `pr`, `csharp-tests.md`, `prototype.md` and the `flow` agent are ours. The other files are derived from [mattpocock/skills](https://github.com/mattpocock/skills) at `6634aff`, with these changes:

- Each is a plain file inside `refine/` or `implement/`, its frontmatter removed, and links to another skill point to that file instead.
- `to-spec` and `to-tickets` still ask before saving.
- `to-spec`, `to-tickets` and `wayfinder` take the tracker only from the project's `CLAUDE.md`, instead of a setup skill.
- The code examples in `tdd` and `codebase-design` are in C#, following `csharp-tests`; the text around them is unchanged.

To update them, copy each derived skill's files again from upstream (leaving out its `agents/` folder), reapply these changes, and update the commit above. Upstream's `diagnosing-bugs`, `teach` and `prototype` are not used.

## License

MIT. The notice below covers this repository and the skills derived from mattpocock/skills.

```
Copyright (c) 2026 leonardotomascostadasilva
Copyright (c) 2026 Matt Pocock

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```
