# Maestro

Refine a request, implement it test-first, review it and open a pull request, one stage per conversation, with specs and tickets kept as local markdown. Most skills are copied unchanged from [mattpocock/skills](https://github.com/mattpocock/skills) at `6634aff`; `refine`, `csharp-tests`, `prototype` and the `maestro` agent are ours, and a few skills differ by one frontmatter line.

## Install

In Claude Code:

```
/plugin marketplace add leonardotomascostadasilva/ai-plugins
/plugin install maestro@maestro
```

`to-spec`, `to-tickets` and `wayfinder` publish to an issue tracker. Here the tracker is always local markdown files under `.scratch/`, which git ignores and nobody commits. Put this in each repository's `CLAUDE.md`; without it they ask you to run the upstream `/setup-matt-pocock-skills`, which this plugin leaves out:

```markdown
## Agent skills

### Issue tracker

Local markdown files, never committed: one folder per feature at `.scratch/<feature-slug>/`, the spec at `spec.md`, one ticket per file at `issues/<NN>-<slug>.md` with a `Status:` line and a `Blocked by:` line. A wayfinder map is `.scratch/<effort>/map.md`. `.scratch/` is in `.gitignore`: never stage or commit it, and never publish to GitHub Issues or another tracker.

### Domain docs

Single context: `GLOSSARY.md` at the root and ADRs in `docs/adr/`.

### Git

Work on a `feature/<feature-slug>` branch, never on the default branch: create it before the first commit of a feature. Pull requests go to the default branch and are never merged by an agent.
```

Then add `.scratch/` to the repository's `.gitignore`. Each project's rules live there, in its own `CLAUDE.md`, and its permissions in its own `.claude/settings.json` (below); the plugin ships neither.

## Use

| Stage | Skills | What you get |
| --- | --- | --- |
| Refine | `/maestro:refine` | Picks the path by size: for work one session can hold, a relentless interview (`grilling` with `domain-modeling`) that also writes the glossary and ADRs; for bigger work, `wayfinder`, which maps it as decision tickets. You can still call `/maestro:wayfinder` directly. `wayfinder` maps work too big for one session as decision tickets. |
| Spec | `/maestro:to-spec` | The conversation turned into `.scratch/<feature>/spec.md`. |
| Tasks | `/maestro:to-tickets` | Tracer-bullet tickets in `.scratch/<feature>/issues/`, each with its blocking edges. |
| Implement | `/maestro:tdd` | Red → green, one test at a time. In C#, Claude loads `csharp-tests` and the tests follow it. |
| Review | Claude Code's `/code-review` | Configure what it checks in your `CLAUDE.md`. |
| Bugs | `/maestro:diagnosing-bugs` | A feedback loop first, then the cause. |
| Learn | `/maestro:teach` | Lessons, missions and learning records in your workspace. |

The skills you type are the seven above: `refine`, `wayfinder`, `to-spec`, `to-tickets`, `tdd`, `diagnosing-bugs` and `teach`. Six more are loaded by them and hidden from the `/` menu with `user-invocable: false`, a line we add to the upstream text:
- `refine` and `wayfinder` call `grilling`, `domain-modeling`, `research` and `prototype`;
- `tdd` calls `codebase-design`;
- Claude loads `csharp-tests` with `tdd` in C#.

The other changes to the upstream text: `to-spec` and `to-tickets` lose `disable-model-invocation: true`, so the `maestro` agent can run them, and they still ask before publishing. The code examples in `tdd` (`tests.md`, `mocking.md`) and `codebase-design` are in C# (xUnit, NSubstitute, following `csharp-tests`) instead of TypeScript; the text around them is unchanged.

## The maestro agent

To be led through the stages instead of typing each skill, start the session with the agent:

```
claude --agent maestro:maestro
```

or set `"agent": "maestro:maestro"` in the project's `.claude/settings.json`. It reads `.scratch/<feature>/` to find the stage and runs one stage per conversation:

1. **Refine**: `refine`, `to-spec` and `to-tickets` in one conversation, with you answering and approving.
2. **Implement**: `tdd` on one ticket; a failing test or build is fixed and run again until the suite passes; then a commit and `Status: done`.
3. **Review**: `/code-review --fix` on the branch, the fixes committed, the findings in `review.md`.
4. **PR**: the branch pushed and a pull request opened to the default branch, never merged; its URL goes into `review.md`.

Each stage ends with four lines (`Done:`, `Next:`, `Open:`, and "Run /clear and say continue"). Whatever the next stage needs goes into the files, not the chat: the spec, the tickets with their `Status:` and `Notes:`, and `review.md` are the state, so `/clear` loses nothing. The agent's prompt is the session's system prompt, so it survives `/clear`.

From implement onwards you can leave it alone. After refine, from the project root:

```bash
python3 <plugin>/scripts/autopilot.py
```

It runs each ticket, the review and the PR in a fresh `claude -p` session, which is the `/clear`, prints one line per stage and stops when the pull request is open. A stage that changes nothing gets one more try; a second miss stops the loop with the agent's question. It also stops when the five-hour window passes 95% (`--max-window`). Arguments after `--` go to `claude`; the default is `--permission-mode acceptEdits`, so allow your build and test commands in `.claude/settings.json`. Each stage's tokens and cost go to `.scratch/<feature>/autopilot.tsv`.

A fresh context per stage is what keeps the tokens down: in the .NET cron test, nine tickets in fresh sessions used 4.2M tokens where four tickets in a long-running factory used 6.9M.

## Settings

A plugin cannot ship permission rules, so put them in each project: copy [`templates/settings.json`](templates/settings.json) to `.claude/settings.json` and adjust it. It allows read-only git commands, denies pushes to `main` or `master`, force pushes, `--no-verify`, `commit -n` and changing `core.hooksPath`, and blocks reading `.env`, keys and `secrets/`. Its `sandbox` block confines Bash to the project and lets network traffic reach only the listed domains; sandboxed commands run without a prompt (`autoAllowBashIfSandboxed`). On Linux the sandbox needs `bubblewrap` and `socat`; without them Claude Code warns and runs unsandboxed. This repository uses the same permissions in its own [`.claude/settings.json`](.claude/settings.json). A permission rule cannot tell which branch is checked out, so the branch rule is the project's: the `### Git` section of its `CLAUDE.md`, as in the example above.

## Updating the skills

Copy each skill folder again from [mattpocock/skills](https://github.com/mattpocock/skills), leaving out `agents/` (Codex metadata), add `user-invocable: false` back to the hidden ones, remove `disable-model-invocation: true` from `to-spec` and `to-tickets`, keep the C# examples in `tdd` and `codebase-design`, skip `prototype` (ours: a throwaway C# console app, where the upstream one builds HTML and UI prototypes), and update the commit above.

## License

MIT. Every skill except `refine`, `csharp-tests` and `prototype` is Matt Pocock's (MIT, see [`LICENSE-mattpocock`](LICENSE-mattpocock)).
