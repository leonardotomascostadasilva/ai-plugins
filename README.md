# Maestro

A Claude Code plugin whose core is **planning**: a relentless interview that keeps the glossary and ADRs (`grilling` + `domain-modeling`), `wayfinder` for work too big for one session, and `refine`, which turns it all into an approved spec and tracer-bullet tickets with their blocking edges. Those tickets are what you hand to Claude to execute in parallel, for example as a [Claude Code project](#running-the-tickets-in-parallel).

It also ships a sequential path for the execution, in four stages: **refine**, **implement**, **review** and **pr**. Each stage runs in its own conversation, with `/clear` in between, so no conversation carries more context than one stage needs. The spec, the tickets and the review notes live on your issue tracker, so clearing loses nothing.

Tests are written test-first, and C# tests follow fixed house conventions.

## Quick start

1. Install the plugin in Claude Code:

   ```
   /plugin marketplace add leonardotomascostadasilva/ai-plugins
   /plugin install maestro@maestro
   ```

2. In each project, add an `## Agent skills` section to `CLAUDE.md` (see [Project configuration](#project-configuration)) and add `.scratch/` to `.gitignore`.
3. Optionally copy this repository's [`.claude/settings.json`](.claude/settings.json) into the project (see [Permissions](#permissions)).
4. Start with `/maestro:refine <what you want>`.

## The flow

Refine is the stage to rely on. Implement, review and pr are the sequential alternative to a parallel project, one ticket per conversation.

| Stage | Type | What happens |
| --- | --- | --- |
| Refine | `/maestro:refine` | A relentless interview that also keeps the glossary and ADRs, then a spec and tracer-bullet tickets with their blocking edges, each approved by you before it is saved. Work too big for one session is mapped as decision tickets first. |
| Implement | `/maestro:implement` | One ticket per conversation, the next ready one unless you name it. Red → green, one test at a time; failing tests or builds are fixed until the suite passes; then a commit and the ticket marked done. |
| Review | `/maestro:review` | Once every ticket is done, in a fresh conversation: Claude Code's `/code-review --fix` on the whole branch, the fixes committed and the findings written to the review notes. |
| PR | `/maestro:pr` | The branch pushed and a pull request opened to the default branch, with the spec's summary and the review notes. Never merged. |

Every stage ends with three lines, `Done:`, `Next:` and `Open:`: what it left, the next stage to type, and anything waiting on you.

### Running the tickets in parallel

`refine` ends with a spec and tickets that already say what blocks what, which is the list of tasks a Claude Code project wants: its coordinator starts one thread per task, each on its own branch, and the thread opens and watches its pull request. Planning stays with Maestro; the execution is delegated.

1. Run `/maestro:refine` until the spec and the tickets are approved and published.
2. Create a project on the Code tab. Set its goal to the spec and point it at the repository.
3. Give the coordinator the instructions below.
4. Optionally run `/maestro:review` on the finished branch (see below).

Things to settle first:

- **The tracker must be reachable by the threads.** The local tracker lives in `.scratch/`, which git ignores, so a thread working on its own branch in the cloud does not see it. For cloud threads use Jira or another tracker with a connector, or put the tickets in the project's library. With the local tracker, run the threads on your computer instead.
- **Only independent tickets run side by side.** A ticket's code builds on its blockers, so it waits until they are merged.
- **The review is not part of a project.** Threads fix CI failures and review comments, but nobody reviews the whole branch. `/maestro:review` on Opus found and fixed three bugs in Sonnet code (see [Why one stage per conversation](#why-one-stage-per-conversation)), so it stays worth running once everything is merged.
- **Conventions travel with the plugin.** Keep `tdd` and `csharp-tests` installed so threads follow them, or name them in the instructions.
- **Projects are in beta** and being released gradually to the Pro and Max plans, and several threads at once use the plan's limits faster than one session.

Instructions to give the coordinator (adjust the numbers):

```text
The spec and the tickets are on the issue tracker described in CLAUDE.md. Work the tickets labelled ready-for-agent, one thread per ticket, one branch and one pull request each.
- Start a ticket only when every ticket that blocks it is done and merged. Run at most 3 threads at once.
- In each thread, follow the tdd skill (and csharp-tests for C#): one failing test, then the code, until the suite passes. Use the glossary's words and respect the ADRs.
- Show me the plan before the first thread starts, and update me when a ticket's pull request is ready to merge. Never merge on your own.
- If a thread finds the ticket is wrong or a decision is missing, stop that thread and tell me; do not guess.
```

To keep the usage down, leave the coordinator on low effort, since it mostly routes work, and default the threads to a smaller model, switching in the thread for the harder tickets.

### Models

Each skill names its model in its frontmatter, so a stage runs on it whatever the session's model is:

- **Opus** for the thinking: `refine` and everything it loads (`grilling`, `domain-modeling`, `to-spec`, `to-tickets`, `wayfinder`, `research`, `prototype`), and `review`, the safety net for code written on Sonnet.
- **Sonnet** for the doing: `implement` and what it loads (`tdd`, `codebase-design`, `csharp-tests`), and `pr`. The approved spec and ticket already settle what to build.

To change one, edit the `model:` line of its `SKILL.md`; delete it to use the session's model.

### The agent

To be led instead of typing each stage, start the session with the agent:

```bash
claude --agent maestro:flow
```

or set `"agent": "maestro:flow"` in the project's `.claude/settings.json`. It reads the tracker, calls the skill for the stage the feature is at, and then asks you to `/clear` and say *continue*. Its prompt is the session's system prompt, so it survives `/clear`.

### Why one stage per conversation

A fresh context per stage keeps the tokens down, and the model split keeps the cost down. In a .NET test project (an abstract cron worker library, four tickets), implementing the tickets cost $3.36 on Opus and $0.85 on Sonnet, and the whole flow used 6.1M tokens and $4.84 all on Opus, against 3.5M tokens and $2.51 with implement on Sonnet. The review on Opus found and fixed three bugs in the Sonnet code.

## What is inside

You type `refine`, `implement`, `review` and `pr`, and `wayfinder` to map a large effort directly. The rest is loaded by them and hidden from the `/` menu:

| Skill | Used by | Purpose |
| --- | --- | --- |
| `grilling` | refine, wayfinder | The interview: one question at a time, each with a recommended answer. |
| `domain-modeling` | refine | Keeps `GLOSSARY.md` and the ADRs as decisions settle. |
| `to-spec` | refine | Turns the conversation into a spec. |
| `to-tickets` | refine | Splits the spec into tracer-bullet tickets with blocking edges. |
| `wayfinder` | refine | Maps work too big for one session as decision tickets. |
| `research` | wayfinder | Investigates a question against primary sources and saves the findings as a Markdown file. |
| `prototype` | wayfinder | A throwaway C# console app that answers one design question. |
| `tdd` | implement | Red → green, one vertical slice at a time. |
| `codebase-design` | tdd | Vocabulary for deep modules, interfaces and seams. |
| `csharp-tests` | tdd, in C# | One test class per production class, setup inside each test, `//Arrange` `//Act` `//Assert`, `Method_Scenario_Result` names, xUnit, NSubstitute and `FakeTimeProvider`. |

## Project configuration

Every skill reads the project's `CLAUDE.md`. The skills hold no tracker details of their own: paths, statuses, blocking and where the review notes go all come from its `### Issue tracker` section, so moving from local files to Jira means replacing only that section. Without it, the skills stop and ask for it.

Start the section with `## Agent skills`, then pick one tracker.

**Local tracker** (the usual choice; nothing is committed):

```markdown
### Issue tracker

Local markdown under `.scratch/`, which git ignores: never stage or commit it, and never publish to another tracker.

- **Spec**: `.scratch/<feature-slug>/spec.md`, with `Status: ready-for-agent` under its title.
- **Tickets**: one file per ticket at `.scratch/<feature-slug>/issues/<NN>-<slug>.md`, numbered from `01` in dependency order, the number its id. `Status:` is `ready-for-agent` or `done`; `Blocked by:` lists the numbers it waits on; decisions and blockers for the next session go under `Notes:`.
- **Review notes**: `.scratch/<feature-slug>/review.md`.
- **Wayfinding**: the map is `.scratch/<effort>/map.md` and its tickets are files in `.scratch/<effort>/issues/` with `Type:` (the `wayfinder:<type>` label), `Status:` (`open`, `claimed` or `closed`) and `Blocked by:` lines. A resolution comment is a `## Resolution` section; closing is `Status: closed`; the frontier is the open tickets whose blockers are all closed.
```

**Jira** (fill in the placeholders):

```markdown
### Issue tracker

Jira project `<KEY>`, reached through <the Atlassian connector | the `<cli>` CLI>.

- **Spec**: an `<Epic>` labelled `ready-for-agent`.
- **Tickets**: one `<Story>` per ticket under the epic, created in dependency order, its key its id. Ready is the `ready-for-agent` label; done is the Done status; blocking is the "is blocked by" link; decisions and blockers for the next session are comments.
- **Review notes**: `.scratch/<feature-slug>/review.md`, local and never committed.
- **Wayfinding**: the map is an `<Epic>` labelled `wayfinder:map`, its tickets labelled `wayfinder:<type>`, blocking by "is blocked by" links. A resolution is a comment; closing is the Done status; the frontier is the open tickets whose blockers are all Done.
```

Then, for either tracker:

```markdown
### Domain docs

Single context: `GLOSSARY.md` at the root and ADRs in `docs/adr/`.

### Git

Work on a `feature/<feature-slug>` branch, never on the default branch: create it before the first commit of a feature. Pull requests go to the default branch and are never merged by an agent.
```

Add `.scratch/` to `.gitignore` with either tracker: it holds the review notes, and the local tracker.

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

`refine`, `implement`, `review`, `pr`, `csharp-tests`, `prototype` and the `flow` agent are ours. The other skills are derived from [mattpocock/skills](https://github.com/mattpocock/skills) at `6634aff`, with these changes:

- The hidden ones carry `user-invocable: false`.
- `to-spec` and `to-tickets` can be called by the model, so `refine` can call them; they still ask before saving.
- `to-spec`, `to-tickets` and `wayfinder` take the tracker only from the project's `CLAUDE.md`, instead of a setup skill.
- The code examples in `tdd` and `codebase-design` are in C#, following `csharp-tests`; the text around them is unchanged.
- Each carries a `model:` line (see [Models](#models)).

To update them, copy each derived skill folder again from upstream (leaving out its `agents/` folder), reapply these changes, and update the commit above. Upstream's `diagnosing-bugs`, `teach` and `prototype` are not used.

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
