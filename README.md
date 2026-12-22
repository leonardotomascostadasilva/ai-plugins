# Maestro

A small Claude Code plugin with one skill, `refine`: an interview that settles a card before any code is written. Implementing, opening the PR and reviewing are left to Claude Code itself.

## Quick start

```
/plugin marketplace add leonardotomascostadasilva/ai-plugins
/plugin install maestro@maestro
```

Then start with `/maestro:refine <the card or what you want>`. No project configuration is required. Requests work in English or Portuguese.

## The flow

| Conversation | Type | What happens |
| --- | --- | --- |
| 1 | `/maestro:refine` | An interview with clickable questions: each has a recommended option, alternatives and room for your own answer, and what you choose decides the next question. It goes on until every branch of the decision tree is settled; say *chega* (or *enough*) to stop earlier. Ends with a short summary in the chat. |
| 1 | *pode implementar* (or *implement it*) | A plain request, no skill: Claude writes the code and its tests from what was decided. |
| 1 | *abre o PR* (or *open the PR*) | A plain request, no skill: Claude pushes the branch and opens the pull request. |
| 2 | `/clear`, then `/code-review --fix` | Claude Code's own review, in a context that did not write the code. |
| 2 | *commita e sobe as correções* (or *commit and push the fixes*) | Only if the review changed something: the fixes go to the same pull request. |

For a change that needs no interview, just ask for it.

### Changing windows after refine

Staying in one conversation is cheaper, but you may want a new one: the context got long, you want another model for the code, or you will continue later. Say *salvar* (or *save it*) at the end of refine. It writes the decisions, the behaviours to test and the relevant files to `.scratch/refine-<slug>.md`; then `/clear` and ask *implementa o .scratch/refine-<slug>.md* (or *implement .scratch/refine-<slug>.md*). Delete the file when you are done with it. Nothing is saved unless you ask. Add `.scratch/` to the project's `.gitignore`.

To return to the same conversation instead, use `claude --resume`.

### Keeping the cost down

- **One conversation until the PR.** What refine read about the code is reused when implementing instead of being read again.
- **No subagents, specs or tickets.** Refine starts no subagents and writes no files unless you ask to save the refinement.
- **One model per conversation.** Switching models midway loses the prompt cache. Sonnet is worth trying for simple cards; use Opus where the decisions are hard.
- **Review effort to match.** `/code-review low --fix` or `medium` is a reasonable start for a small change.

Compare with `/cost` before each `/clear`.

## Project configuration

The plugin needs none. Rules for the code belong in the project's `CLAUDE.md`, which Claude Code follows without a skill. For example:

```markdown
### Git

Work on a `feature/<slug>` branch, never on the default branch.

### Tests

Run the whole suite before committing.

### Pull requests

Template: `.github/pull_request_template.md`. Title: `<card>: <summary>`. Open as draft.
```

## Upgrading from 11.x

`/maestro:implement` and its C# test conventions are gone: ask for the implementation in plain words. To keep any of its rules, copy them from [the last version that had them](https://github.com/leonardotomascostadasilva/ai-plugins/tree/b77158d/skills/implement) to the project's `CLAUDE.md`.

## Where the skill comes from

The interview is condensed from [mattpocock/skills](https://github.com/mattpocock/skills) at `6634aff`.

## License

MIT. The notice below covers this repository and the skill derived from mattpocock/skills.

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
