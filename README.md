# Maestro

Refine a request, implement it test-first, review it and open a pull request, one stage per conversation. Most skills are copied from [mattpocock/skills](https://github.com/mattpocock/skills) at `6634aff`; `setup`, `refine`, `implement`, `review`, `pr`, `csharp-tests` and `prototype` are ours.

## Install

In Claude Code:

```
/plugin marketplace add leonardotomascostadasilva/ai-plugins
/plugin install maestro@maestro
```

Then, in each repository, run `/maestro:setup`. It writes the `## Agent skills` section of the project's `CLAUDE.md`, which every skill reads:

- **Issue tracker**: local markdown under `.scratch/` by default, which git ignores and nobody commits (setup adds it to `.gitignore`), or Jira. The skills hold no tracker details: paths, statuses, blocking and where the review notes go all come from this section. To switch to Jira later, run `/maestro:setup` again; only the tracker part changes. Without the section, the skills ask you to run setup.
- **Domain docs**: `GLOSSARY.md` and `docs/adr/`.
- **Git**: work on `feature/<feature-slug>`, pull requests to the default branch, never merged by an agent.

It also offers to copy the [settings template](templates/settings.json) (see Settings). The plugin ships no project's rules: each project keeps them in its own `CLAUDE.md` and `.claude/settings.json`.

## Use

Type one stage per conversation and `/clear` between them. The spec, the tickets and the review notes live on the tracker, so `/clear` loses nothing.

| Stage | Skill | What you get |
| --- | --- | --- |
| Refine | `/maestro:refine` | A relentless interview (`grilling` with `domain-modeling`, which also writes the glossary and ADRs), then the spec (`to-spec`) and tracer-bullet tickets with their blocking edges (`to-tickets`), each approved by you. Work too big for one session goes through `wayfinder` first. |
| Implement | `/maestro:implement` | One ticket per conversation, the next ready one unless you name it: `tdd` red → green, failures fixed until the suite passes, a commit and the ticket marked done. In C#, the tests follow `csharp-tests`. |
| Review | `/maestro:review` | In a fresh conversation once every ticket is done: Claude Code's `/code-review --fix` on the branch, the fixes committed, the findings in the review notes. |
| PR | `/maestro:pr` | The branch pushed and a pull request opened to the default branch, never merged. |

Each stage ends with three lines, `Done:`, `Next:` and `Open:`, that say what it left and which stage comes next.

Also typed: `/maestro:setup`, `/maestro:wayfinder` to map a large effort directly, and `/maestro:teach` for lessons, missions and learning records. The rest is loaded by these and hidden from the `/` menu with `user-invocable: false`:

- `refine` calls `grilling`, `domain-modeling`, `to-spec` and `to-tickets`; `wayfinder` calls `research`, `prototype` and `grilling`;
- `implement` calls `tdd`, which calls `codebase-design`;
- Claude loads `csharp-tests` with `tdd` in C#.

A fresh context per stage is what keeps the tokens down: in the .NET cron test, nine tickets in fresh sessions used 4.2M tokens where four tickets in a long-running factory used 6.9M.

## Changes to the upstream skills

- `user-invocable: false` on the hidden ones, `to-spec`, `to-tickets` and `tdd` included.
- `to-spec` and `to-tickets` lose `disable-model-invocation: true`, so `refine` can call them; they still ask before publishing.
- `to-spec`, `to-tickets` and `wayfinder` read the tracker only from the project's `CLAUDE.md` and point to `/maestro:setup` instead of `/setup-matt-pocock-skills`.
- The code examples in `tdd` (`tests.md`, `mocking.md`) and `codebase-design` are in C# (xUnit, NSubstitute, following `csharp-tests`) instead of TypeScript; the text around them is unchanged.
- `prototype` is ours: a throwaway C# console app, where the upstream one builds HTML and UI prototypes.

## Settings

A plugin cannot ship permission rules, so put them in each project: copy [`templates/settings.json`](templates/settings.json) to `.claude/settings.json` and adjust it. It allows read-only git commands, denies pushes to `main` or `master`, force pushes, `--no-verify`, `commit -n` and changing `core.hooksPath`, and blocks reading `.env`, keys and `secrets/`. Its `sandbox` block confines Bash to the project and lets network traffic reach only the listed domains; sandboxed commands run without a prompt (`autoAllowBashIfSandboxed`). On Linux the sandbox needs `bubblewrap` and `socat`; without them Claude Code warns and runs unsandboxed. This repository uses the same permissions in its own [`.claude/settings.json`](.claude/settings.json). A permission rule cannot tell which branch is checked out, so the branch rule is the project's: the `### Git` section of its `CLAUDE.md`.

## Updating the skills

Copy each upstream skill folder again from [mattpocock/skills](https://github.com/mattpocock/skills), leaving out `agents/` (Codex metadata) and the skills this plugin drops or replaces (`diagnosing-bugs`, `prototype`), reapply the changes above, and update the commit at the top.

## License

MIT. Every skill except `setup`, `refine`, `implement`, `review`, `pr`, `csharp-tests` and `prototype` is Matt Pocock's (MIT, see [`LICENSE-mattpocock`](LICENSE-mattpocock)).
