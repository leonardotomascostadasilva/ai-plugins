# Maestro

A small Claude Code plugin for taking a card to a pull request without spending more than the card is worth. You refine, implement and open the PR in **one conversation**, then review it in a **fresh one**.

## Quick start

```
/plugin marketplace add leonardotomascostadasilva/ai-plugins
/plugin install maestro@maestro
```

Then start with `/maestro:refine <the card or what you want>`. No project configuration is required. Requests work in English or Portuguese.

## The flow

| Conversation | Type | What happens |
| --- | --- | --- |
| 1 | `/maestro:refine` | An interview about the decisions the change needs, each question with a recommended answer. Updates the glossary and ADRs only when there is something to record. Ends with a short summary in the chat. |
| 1 | `/maestro:implement` | The code and its tests, with the C# test conventions. Runs the affected tests while working and the whole suite at the end, then commits. |
| 1 | *abre o PR* (or *open the PR*) | A plain request, no skill: Claude pushes the branch and opens the pull request from your template. |
| 2 | `/clear`, then `/code-review --fix` | Claude Code's own review, in a context that did not write the code. |
| 2 | *commita e sobe as correções* (or *commit and push the fixes*) | Only if the review changed something: the fixes go to the same pull request. |

For a change that needs no interview, start at `/maestro:implement <what you want>`.

### Changing windows after refine

Staying in one conversation is cheaper, but you may want a new one: the context got long, you want another model for the code, or you will continue later. Say *salvar* (or *save it*) at the end of refine. It writes the decisions, the behaviours to test and the relevant files to `.scratch/refine-<slug>.md`; then `/clear` and `/maestro:implement <slug>` picks it up, and deletes the file after its commit. Nothing is saved unless you ask. Add `.scratch/` to the project's `.gitignore`.

To return to the same conversation instead, use `claude --resume`.

### Keeping the cost down

- **One conversation until the PR.** What refine read about the code is reused by implement instead of being read again.
- **No subagents, specs or tickets.** The Maestro skills start no subagents and write no planning files unless you ask to save the refinement.
- **One model per conversation.** Switching models midway loses the prompt cache. Sonnet is worth trying for simple cards; use Opus where the decisions are hard.
- **Review effort to match.** `/code-review low --fix` or `medium` is a reasonable start for a small change.
- **Big work is split first.** If a request does not fit one conversation, refine proposes smaller cards and handles the first.

Compare with `/cost` before each `/clear`.

## Project configuration

All optional, in the project's `CLAUDE.md`:

```markdown
### Git

Work on a `feature/<slug>` branch, never on the default branch.

### Pull requests

Template: `.github/pull_request_template.md`. Title: `<card>: <summary>`. Open as draft.
```

Without them, `implement` creates a `feature/<slug>` branch and the pull request uses the repository's template if it has one. The glossary lives in `GLOSSARY.md` and the ADRs in `docs/adr/`, both created when first needed.

## Upgrading from 8.x

`/maestro:pr`, specs, tickets, wayfinder, prototypes and parallel worktrees are gone. The `### Issue tracker` section in `CLAUDE.md` is no longer read, so you can delete it. Finish any feature with open tickets on 8.x first.

## Where the skills come from

The interview, the glossary and ADR practice, and the testing rules are condensed from [mattpocock/skills](https://github.com/mattpocock/skills) at `6634aff`. `ADR-FORMAT.md` and `GLOSSARY-FORMAT.md` come from there too. `csharp-tests.md` and the rest are ours.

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
