# Maestro

Refine a request, implement it test-first, review it and open a pull request, one stage per conversation, with specs and tickets kept as local markdown. Most skills are copied unchanged from [mattpocock/skills](https://github.com/mattpocock/skills) at `6634aff`; `setup`, `refine`, `csharp-tests`, `prototype` and the `maestro` agent are ours, and a few skills differ by one frontmatter line.

## Install

In Claude Code:

```
/plugin marketplace add leonardotomascostadasilva/ai-plugins
/plugin install maestro@maestro
```

Then, in each repository, run `/maestro:setup`. It writes the `## Agent skills` section of the project's `CLAUDE.md`, which `to-spec`, `to-tickets`, `wayfinder` and the `maestro` agent read:

- **Issue tracker**: local markdown under `.scratch/` by default, which git ignores and nobody commits (setup adds it to `.gitignore`), or Jira. Without the section, the skills ask you to run setup. The skills and the agent hold no tracker details: paths, statuses, blocking and where the review notes go all come from this section, so to switch to Jira later, run `/maestro:setup` again: only the tracker part changes.
- **Domain docs**: `GLOSSARY.md` and `docs/adr/`.
- **Git**: work on `feature/<feature-slug>`, pull requests to the default branch, never merged by an agent.

It also offers to copy the [settings template](templates/settings.json) (below). The plugin ships no project's rules: each project keeps them in its own `CLAUDE.md` and `.claude/settings.json`.

## Use

| Stage | Skills | What you get |
| --- | --- | --- |
| Setup | `/maestro:setup` | The tracker, domain docs and git rules in the project's `CLAUDE.md`, once per repository. |
| Refine | `/maestro:refine` | Picks the path by size: for work one session can hold, a relentless interview (`grilling` with `domain-modeling`) that also writes the glossary and ADRs; for bigger work, `wayfinder`, which maps it as decision tickets. You can still call `/maestro:wayfinder` directly. `wayfinder` maps work too big for one session as decision tickets. |
| Spec | `/maestro:to-spec` | The conversation turned into a spec on your tracker. |
| Tasks | `/maestro:to-tickets` | Tracer-bullet tickets on your tracker, each with its blocking edges. |
| Implement | `/maestro:tdd` | Red → green, one test at a time. In C#, Claude loads `csharp-tests` and the tests follow it. |
| Review | Claude Code's `/code-review` | Configure what it checks in your `CLAUDE.md`. |
| Bugs | `/maestro:diagnosing-bugs` | A feedback loop first, then the cause. |
| Learn | `/maestro:teach` | Lessons, missions and learning records in your workspace. |

The skills you type are the eight above: `setup`, `refine`, `wayfinder`, `to-spec`, `to-tickets`, `tdd`, `diagnosing-bugs` and `teach`. Six more are loaded by them and hidden from the `/` menu with `user-invocable: false`, a line we add to the upstream text:
- `refine` and `wayfinder` call `grilling`, `domain-modeling`, `research` and `prototype`;
- `tdd` calls `codebase-design`;
- Claude loads `csharp-tests` with `tdd` in C#.

The other changes to the upstream text: `to-spec`, `to-tickets` and `wayfinder` read the tracker only from the project's `CLAUDE.md` and point to `/maestro:setup` instead of `/setup-matt-pocock-skills`; `to-spec` and `to-tickets` lose `disable-model-invocation: true`, so the `maestro` agent can run them, and they still ask before saving. The code examples in `tdd` (`tests.md`, `mocking.md`) and `codebase-design` are in C# (xUnit, NSubstitute, following `csharp-tests`) instead of TypeScript; the text around them is unchanged.

## The maestro agent

To be led through the stages instead of typing each skill, start the session with the agent:

```
claude --agent maestro:maestro
```

or set `"agent": "maestro:maestro"` in the project's `.claude/settings.json`. It reads the feature's spec, tickets and review notes from the tracker that setup configured to find the stage, and runs one stage per conversation:

1. **Refine**: `refine`, `to-spec` and `to-tickets` in one conversation, with you answering and approving.
2. **Implement**: `tdd` on one ticket; a failing test or build is fixed and run again until the suite passes; then a commit and the ticket marked done.
3. **Review**: `/code-review --fix` on the branch, the fixes committed, the findings in the review notes.
4. **PR**: the branch pushed and a pull request opened to the default branch, never merged; its URL goes into the review notes.

Each stage ends with four lines (`Done:`, `Next:`, `Open:`, and "Run /clear and say continue"). Whatever the next stage needs goes into the tracker, not the chat: the spec, the tickets and the review notes are the state, so `/clear` loses nothing. The agent's prompt is the session's system prompt, so it survives `/clear`.

From implement onwards you can leave it alone. After refine, from the project root:

```bash
python3 <plugin>/scripts/autopilot.py
```

It runs each ticket, the review and the PR in a fresh `claude -p` session, which is the `/clear`, prints one line per stage and stops when the pull request is open. A stage that changes nothing gets one more try; a second miss stops the loop with the agent's question. It also stops when the five-hour window passes 95% (`--max-window`). Arguments after `--` go to `claude`; the default is `--permission-mode acceptEdits`, so allow your build and test commands in `.claude/settings.json`. Each stage's tokens and cost go to `.scratch/<feature>/autopilot.tsv`.

A fresh context per stage is what keeps the tokens down: in the .NET cron test, nine tickets in fresh sessions used 4.2M tokens where four tickets in a long-running factory used 6.9M.

## Settings

A plugin cannot ship permission rules, so put them in each project: copy [`templates/settings.json`](templates/settings.json) to `.claude/settings.json` and adjust it. It allows read-only git commands, denies pushes to `main` or `master`, force pushes, `--no-verify`, `commit -n` and changing `core.hooksPath`, and blocks reading `.env`, keys and `secrets/`. Its `sandbox` block confines Bash to the project and lets network traffic reach only the listed domains; sandboxed commands run without a prompt (`autoAllowBashIfSandboxed`). On Linux the sandbox needs `bubblewrap` and `socat`; without them Claude Code warns and runs unsandboxed. This repository uses the same permissions in its own [`.claude/settings.json`](.claude/settings.json). A permission rule cannot tell which branch is checked out, so the branch rule is the project's: the `### Git` section of its `CLAUDE.md`, as in the example above.

## Updating the skills

Copy each skill folder again from [mattpocock/skills](https://github.com/mattpocock/skills), leaving out `agents/` (Codex metadata), add `user-invocable: false` back to the hidden ones, keep the tracker wording in `to-spec`, `to-tickets` and `wayfinder`, remove `disable-model-invocation: true` from `to-spec` and `to-tickets`, keep the C# examples in `tdd` and `codebase-design`, skip `prototype` (ours: a throwaway C# console app, where the upstream one builds HTML and UI prototypes), and update the commit above.

## License

MIT. Every skill except `setup`, `refine`, `csharp-tests` and `prototype` is Matt Pocock's (MIT, see [`LICENSE-mattpocock`](LICENSE-mattpocock)).
