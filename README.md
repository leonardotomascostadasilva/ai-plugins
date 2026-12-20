# Maestro

Refine a request, implement it test-first, review it and open a pull request, one stage per conversation. Most skills are copied from [mattpocock/skills](https://github.com/mattpocock/skills) at `6634aff`; `refine`, `implement`, `review`, `pr`, `csharp-tests`, `prototype` and the `maestro` agent are ours.

## Install

In Claude Code:

```
/plugin marketplace add leonardotomascostadasilva/ai-plugins
/plugin install maestro@maestro
```

Then give each repository an `## Agent skills` section in its `CLAUDE.md`, which every skill reads. The skills hold no tracker details: paths, statuses, blocking and where the review notes go all come from the `### Issue tracker` part, so switching from local files to Jira is replacing that part. Without it, the skills stop and ask for it. Add `.scratch/` to `.gitignore` either way: it holds the review notes, and the local tracker.

Local tracker (the usual choice):

```markdown
### Issue tracker

Local markdown under `.scratch/`, which git ignores: never stage or commit it, and never publish to another tracker.

- **Spec**: `.scratch/<feature-slug>/spec.md`, with `Status: ready-for-agent` under its title.
- **Tickets**: one file per ticket at `.scratch/<feature-slug>/issues/<NN>-<slug>.md`, numbered from `01` in dependency order, the number its id. `Status:` is `ready-for-agent` or `done`; `Blocked by:` lists the numbers it waits on; decisions and blockers for the next session go under `Notes:`.
- **Review notes**: `.scratch/<feature-slug>/review.md`.
- **Wayfinding**: the map is `.scratch/<effort>/map.md` and its tickets are files in `.scratch/<effort>/issues/` with `Type:` (the `wayfinder:<type>` label), `Status:` (`open`, `claimed` or `closed`) and `Blocked by:` lines. A resolution comment is a `## Resolution` section; closing is `Status: closed`; the frontier is the open tickets whose blockers are all closed.
```

Or Jira, filling in the placeholders:

```markdown
### Issue tracker

Jira project `<KEY>`, reached through <the Atlassian connector | the `<cli>` CLI>.

- **Spec**: an `<Epic>` labelled `ready-for-agent`.
- **Tickets**: one `<Story>` per ticket under the epic, created in dependency order, its key its id. Ready is the `ready-for-agent` label; done is the Done status; blocking is the "is blocked by" link; decisions and blockers for the next session are comments.
- **Review notes**: `.scratch/<feature-slug>/review.md`, local and never committed.
- **Wayfinding**: the map is an `<Epic>` labelled `wayfinder:map`, its tickets labelled `wayfinder:<type>`, blocking by "is blocked by" links. A resolution is a comment; closing is the Done status; the frontier is the open tickets whose blockers are all Done.
```

Then, for both:

```markdown
### Domain docs

Single context: `GLOSSARY.md` at the root and ADRs in `docs/adr/`.

### Git

Work on a `feature/<feature-slug>` branch, never on the default branch: create it before the first commit of a feature. Pull requests go to the default branch and are never merged by an agent.
```

Each project keeps its own rules in its `CLAUDE.md` and its permissions in `.claude/settings.json` (see Settings); the plugin ships neither.

## Use

Type one stage per conversation and `/clear` between them. The spec, the tickets and the review notes live on the tracker, so `/clear` loses nothing.

| Stage | Skill | What you get |
| --- | --- | --- |
| Refine | `/maestro:refine` | A relentless interview (`grilling` with `domain-modeling`, which also writes the glossary and ADRs), then the spec (`to-spec`) and tracer-bullet tickets with their blocking edges (`to-tickets`), each approved by you. Work too big for one session goes through `wayfinder` first. |
| Implement | `/maestro:implement` | One ticket per conversation, the next ready one unless you name it: `tdd` red → green, failures fixed until the suite passes, a commit and the ticket marked done. In C#, the tests follow `csharp-tests`. |
| Review | `/maestro:review` | In a fresh conversation once every ticket is done: Claude Code's `/code-review --fix` on the branch, the fixes committed, the findings in the review notes. |
| PR | `/maestro:pr` | The branch pushed and a pull request opened to the default branch, never merged. |

Each stage ends with three lines, `Done:`, `Next:` and `Open:`, that say what it left and which stage comes next.

To be led instead of typing each stage, start the session with the agent: `claude --agent maestro:maestro`, or `"agent": "maestro:maestro"` in the project's `.claude/settings.json`. It reads the tracker, calls the skill for the stage the feature is at, and after it asks you to `/clear` and say *continue*. Its prompt is the session's system prompt, so it survives `/clear`.

Also typed: `/maestro:wayfinder`, to map a large effort directly. The rest is loaded by these and hidden from the `/` menu with `user-invocable: false`:

- `refine` calls `grilling`, `domain-modeling`, `to-spec` and `to-tickets`; `wayfinder` calls `research`, `prototype` and `grilling`;
- `implement` calls `tdd`, which calls `codebase-design`;
- Claude loads `csharp-tests` with `tdd` in C#.

A fresh context per stage is what keeps the tokens down: in the .NET cron test, nine tickets in fresh sessions used 4.2M tokens where four tickets in a long-running factory used 6.9M.

## Changes to the upstream skills

- `user-invocable: false` on the hidden ones, `to-spec`, `to-tickets` and `tdd` included.
- `to-spec` and `to-tickets` lose `disable-model-invocation: true`, so `refine` can call them; they still ask before publishing.
- `to-spec`, `to-tickets` and `wayfinder` read the tracker only from the project's `CLAUDE.md` and ask for that section instead of sending you to `/setup-matt-pocock-skills`.
- The code examples in `tdd` (`tests.md`, `mocking.md`) and `codebase-design` are in C# (xUnit, NSubstitute, following `csharp-tests`) instead of TypeScript; the text around them is unchanged.
- `prototype` is ours: a throwaway C# console app, where the upstream one builds HTML and UI prototypes.

## Settings

A plugin cannot ship permission rules, so put them in each project: copy this repository's [`.claude/settings.json`](.claude/settings.json) to the project's `.claude/settings.json` and adjust it. It allows read-only git commands, denies pushes to `main` or `master`, force pushes, `--no-verify`, `commit -n` and changing `core.hooksPath`, and blocks reading `.env`, keys and `secrets/`. Its `sandbox` block confines Bash to the project and lets network traffic reach only the listed domains; sandboxed commands run without a prompt (`autoAllowBashIfSandboxed`). On Linux the sandbox needs `bubblewrap` and `socat`; without them Claude Code warns and runs unsandboxed. A permission rule cannot tell which branch is checked out, so the branch rule is the project's: the `### Git` section of its `CLAUDE.md`.

## Updating the skills

Copy each upstream skill folder again from [mattpocock/skills](https://github.com/mattpocock/skills), leaving out `agents/` (Codex metadata) and the skills this plugin drops or replaces (`diagnosing-bugs`, `teach`, `prototype`), reapply the changes above, and update the commit at the top.

## License

MIT. `refine`, `implement`, `review`, `pr`, `csharp-tests`, `prototype` and the `maestro` agent are ours; every other skill is derived from Matt Pocock's [mattpocock/skills](https://github.com/mattpocock/skills), also MIT.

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
