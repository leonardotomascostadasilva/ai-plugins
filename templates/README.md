# Templates

Scaffolds for every document the skills write, in the style of Obsidian templates. Copy the file, replace each `{{placeholder}}`, and keep everything else as it is:

- Keep headings, their order and their wording. Add no others.
- A block between `<!-- optional -->` and `<!-- /optional -->` stays only when it adds value; otherwise delete it, markers included. Delete the markers of a block you keep.
- A `<!-- … -->` comment is guidance for the writer: delete it once filled.
- `{{date}}` is `YYYY-MM-DD`; `{{NNNN}}` and `{{NN}}` are zero-padded sequence numbers.

| Template | Written by | Lives at |
| --- | --- | --- |
| [adr.md](adr.md) | refine (domain modeling) | `docs/adr/{{NNNN}}-{{slug}}.md` |
| [glossary.md](glossary.md) | refine (domain modeling) | `GLOSSARY.md`, or one per context |
| [glossary-map.md](glossary-map.md) | refine (domain modeling) | `GLOSSARY-MAP.md` |
| [spec.md](spec.md) | refine | the issue tracker |
| [ticket.md](ticket.md) | tasks | `.scratch/{{feature-slug}}/issues/{{NN}}-{{slug}}.md` |
| [issue.md](issue.md) | tasks | the issue tracker |
| [pr.md](pr.md) | pr | the pull request body |
| [settings.json](settings.json) | you, once per project | `.claude/settings.json` |
| [githooks/pre-commit](githooks/pre-commit) | you, once per clone | `.githooks/pre-commit`, with `git config core.hooksPath .githooks` |
| [handoff.md](handoff.md) | maestro, at the end of each window | `.maestro/handoff.md` (ignored by git through `.maestro/.gitignore`) |
