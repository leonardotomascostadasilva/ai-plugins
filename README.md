# Maestro

A Claude Code plugin for **planning**. It takes a request, from a one-line idea to an effort too big for one session, and turns it into an approved spec and a set of tracer-bullet tickets with their blocking edges, all on your issue tracker. Claude then executes those tickets in parallel, for example as a [Claude Code project](#running-the-tickets-in-parallel).

The plugin has one entry point, `/maestro:refine`, plus `/maestro:wayfinder` for mapping a huge effort directly.

## Quick start

1. Install the plugin in Claude Code:

   ```
   /plugin marketplace add leonardotomascostadasilva/ai-plugins
   /plugin install maestro@maestro
   ```

2. In each project, add an `## Agent skills` section to `CLAUDE.md` (see [Project configuration](#project-configuration)). If you use the local tracker, add `.scratch/` to `.gitignore`.
3. Optionally copy this repository's [`.claude/settings.json`](.claude/settings.json) into the project (see [Permissions](#permissions)).
4. Start with `/maestro:refine <what you want>`.

## How to use it

### 1. Plan with `/maestro:refine`

Open Claude Code in the project (terminal, desktop app or the Code tab) and type `/maestro:refine <what you want>`. It reads the tracker section of `CLAUDE.md`, says in one line which path it takes, and follows it:

- **One session can hold it** (one feature or change with a clear destination): a relentless interview. Claude asks in rounds, numbering the questions and giving a recommended answer for each, so "yes" accepts it. It writes `GLOSSARY.md` and the ADRs as decisions settle. When the interview settles, it drafts the spec and then the tickets, and asks for your approval before it publishes each.
- **Too big for one session** (several areas, a destination still in fog, decisions that wait on research or a prototype): [wayfinder](skills/wayfinder/SKILL.md). It maps the effort as decision tickets on the tracker and resolves them one at a time, each in its own session (`/maestro:wayfinder <the map>`), until the way is clear. Then it finishes with the spec and the tickets.

Planning is the part that needs you. Answer the rounds, approve the spec and the tickets, and you are done. Refine ends with three lines, `Done:`, `Next:` and `Open:`: what it left, what to do next, and anything waiting on you.

### 2. Execute

Everything the executors need is on the tracker, so start a fresh conversation or a project: you do not carry the interview along.

#### Running the tickets in parallel

The tickets already say what blocks what, which is the list of tasks a Claude Code project wants: its coordinator starts one thread per task, each on its own branch, and the thread opens and watches its pull request.

1. Run `/maestro:refine` until the spec and the tickets are approved and published.
2. On the Code tab (desktop or web app), create a project. Set its goal to the spec and point it at the repository.
3. In the project's main conversation, paste the instructions below.
4. Follow the threads and pull requests from the project. When a pull request is ready, ask Claude to merge it.

Things to settle first:

- **The tracker must be reachable by the threads.** The local tracker lives in `.scratch/`, which git ignores, so a thread working on its own branch in the cloud does not see it. For cloud threads use Jira (or another tracker with a connector), or put the tickets in the project's library. With the local tracker, run the threads on your computer instead.
- **Only independent tickets run side by side.** A ticket's code builds on its blockers, so it waits until they are merged.
- **Nobody reviews the whole branch.** Threads fix CI failures and review comments on their own pull request, so read the pull requests, or run `/code-review` on the merged result.
- **Conventions go in `CLAUDE.md`.** Threads read it, so put the project's test and code conventions there.
- **Projects are in beta** and being released gradually to the Pro and Max plans. Several threads at once use the plan's limits faster than one session; to keep the usage down, leave the coordinator on low effort, since it mostly routes work, and default the threads to a smaller model, switching in the thread for the harder tickets.

Instructions for the coordinator (adjust the numbers):

```text
The spec and the tickets are on the issue tracker described in CLAUDE.md. Work the tickets labelled ready-for-agent, one thread per ticket, one branch and one pull request each.
- Start a ticket only when every ticket that blocks it is done and merged. Run at most 3 threads at once.
- In each thread, follow the conventions in CLAUDE.md and write the tests first: one failing test, then the code, until the suite passes. Use the glossary's words and respect the ADRs.
- Show me the plan before the first thread starts, and update me when a ticket's pull request is ready to merge. Never merge on your own.
- If a thread finds the ticket is wrong or a decision is missing, stop that thread and tell me; do not guess.
```

#### One ticket at a time

Without projects, open a normal Claude Code session per ticket and ask it to take the next ticket that is ready (`ready-for-agent`, all its blockers done), following the same rules.

## What is inside

You type `refine`, and `wayfinder` to map a large effort directly. The rest is loaded by them and hidden from the `/` menu:

| Skill | Used by | Purpose |
| --- | --- | --- |
| `refine` | you | Chooses by size between the interview and wayfinder, then publishes the spec and the tickets. |
| `wayfinder` | refine, you | Maps work too big for one session as decision tickets and resolves them one at a time. |
| `grilling` | refine, wayfinder | The interview: rounds of questions, each with a recommended answer. |
| `domain-modeling` | refine, wayfinder | Keeps `GLOSSARY.md` and the ADRs as decisions settle. |
| `to-spec` | refine | Turns the conversation into a spec. |
| `to-tickets` | refine | Splits the spec into tracer-bullet tickets with blocking edges. |
| `research` | wayfinder | Investigates a question against primary sources and saves the findings as a Markdown file. |
| `prototype` | wayfinder | A throwaway C# console app that answers one design question. |

Every skill runs on Opus: each names its model in its frontmatter, so it does so whatever the session's model is. To change one, edit the `model:` line of its `SKILL.md`; delete it to use the session's model.

## Project configuration

Every skill reads the project's `CLAUDE.md`. The skills hold no tracker details of their own: paths, statuses, blocking and the wayfinding operations all come from its `### Issue tracker` section, so moving from local files to Jira means replacing only that section. Without it, the skills stop and ask for it.

Start the section with `## Agent skills`, then pick one tracker.

**Local tracker** (nothing is committed; threads in the cloud cannot see it):

```markdown
### Issue tracker

Local markdown under `.scratch/`, which git ignores: never stage or commit it, and never publish to another tracker.

- **Spec**: `.scratch/<feature-slug>/spec.md`, with `Status: ready-for-agent` under its title.
- **Tickets**: one file per ticket at `.scratch/<feature-slug>/issues/<NN>-<slug>.md`, numbered from `01` in dependency order, the number its id. `Status:` is `ready-for-agent` or `done`; `Blocked by:` lists the numbers it waits on; decisions and blockers for the next session go under `Notes:`.
- **Wayfinding**: the map is `.scratch/<effort>/map.md` and its tickets are files in `.scratch/<effort>/issues/` with `Type:` (the `wayfinder:<type>` label), `Status:` (`open`, `claimed` or `closed`) and `Blocked by:` lines. A resolution comment is a `## Resolution` section; closing is `Status: closed`; the frontier is the open tickets whose blockers are all closed.
```

**Jira** (fill in the placeholders; the choice for cloud threads):

```markdown
### Issue tracker

Jira project `<KEY>`, reached through <the Atlassian connector | the `<cli>` CLI>.

- **Spec**: an `<Epic>` labelled `ready-for-agent`.
- **Tickets**: one `<Story>` per ticket under the epic, created in dependency order, its key its id. Ready is the `ready-for-agent` label; done is the Done status; blocking is the "is blocked by" link; decisions and blockers for the next session are comments.
- **Wayfinding**: the map is an `<Epic>` labelled `wayfinder:map`, its tickets labelled `wayfinder:<type>`, blocking by "is blocked by" links. A resolution is a comment; closing is the Done status; the frontier is the open tickets whose blockers are all Done.
```

Then, for either tracker:

```markdown
### Domain docs

Single context: `GLOSSARY.md` at the root and ADRs in `docs/adr/`.

### Git

Work on a `feature/<feature-slug>` branch, never on the default branch: create it before the first commit of a feature. Pull requests go to the default branch and are never merged by an agent.
```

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

`refine` and `prototype` are ours. The other skills are derived from [mattpocock/skills](https://github.com/mattpocock/skills) at `6634aff`, with these changes:

- The hidden ones carry `user-invocable: false`.
- `to-spec` and `to-tickets` can be called by the model, so `refine` can call them; they still ask before saving.
- `to-spec`, `to-tickets` and `wayfinder` take the tracker only from the project's `CLAUDE.md`, instead of a setup skill.
- Each carries a `model:` line (see [What is inside](#what-is-inside)).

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
