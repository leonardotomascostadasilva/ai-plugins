# Maestro

A faithful port of Lauren Tan's [pstack](https://github.com/poteto/plugins/tree/74dd2291e8e37b12fd6dc49b2acbd655c6bdaf12/pstack), for Claude Code and Codex. The original structure, 34 skills, 20 principle skills, 16 playbooks, 29 references, wrapper agent and decision-log helper are retained. See [upstream parity contract](docs/pstack-parity.md), [pinned inventory](docs/pstack-upstream-inventory.tsv) and [MIT license](plugins/maestro/LICENSE).

Maestro is the only plugin in this marketplace. The Go runtime coordinates the Jira workflow and provides local verification and evidence tools. The three control/deslop skills from cursor-team-kit are bundled under [their own MIT license](plugins/maestro/LICENSE.cursor-team-kit).

## Use Maestro in Claude Code

Build the Go coordinator from your trusted local clone, then open a disposable application directory with Maestro:

```sh
pstack_repo=/absolute/path/to/ai-plugins
pstack_bin="$(mktemp -d)"
(cd "$pstack_repo/runtime" && go build -o "$pstack_bin/engineering" .)
cd /absolute/path/to/application
PATH="$pstack_bin:$PATH" claude --plugin-dir "$pstack_repo/plugins/maestro"
```

Start with `/maestro:maestro-mode refinar uma ideia` or use the key of a refined Jira card. For a local trial without Jira access, supply the card text when the implementation skill asks for it. The implementation can stop after local review and verification. Publish a draft when you authorize it.

Standalone skills retain their original names, including `/maestro:arena` and `/maestro:how`. The marketplace is also available after the port is validated and merged:

```text
/plugin marketplace add leonardotomascostadasilva/ai-plugins
/plugin install maestro@ai-plugins
```

## Jira cards

See the [Jira workflow diagrams](docs/maestro-fluxo-jira.md) for the LLM, Go, Jira and GitHub responsibilities.

In Claude Code, invoke `/maestro:maestro-mode` with the intent to refine or implement. A Jira key or link alone prompts for the choice. The direct entries are `/maestro:refinar-card` and `/maestro:implementar-card`. Refinement accepts an idea, meeting notes, chat excerpts or an existing Jira card. The output is a card description suitable for a fresh session. Implementation starts from the refined description or a Jira key or link and pauses for approval before editing. The workflow runs locally. Jira reads and writes, GitHub draft publication and remote CI inspection use the configured MCP connectors. If remote delivery is unavailable, keep the verified candidate and draft text locally.

For a change that benefits from parallel discovery, the Go coordinator can run two read-only investigations with `engineering orchestrate PROJECT RUN investigate --provider claude --model MODEL --execute`. After approving the approach, run `engineering orchestrate PROJECT RUN implement --file CONFIG --provider claude --model MODEL --execute` for each scheduled task. The Go runtime executes the approved regression checks before and after the fix. Register a candidate after the tasks pass. Run `engineering orchestrate PROJECT RUN review --provider claude --model MODEL --execute` for independent review. Review the handoff before recording approval. Provider calls require authorization.

## Other local workflows

Use the same entry point for independent requests.

- `/maestro:maestro-mode investigar por que o worker fica parado` inspects the code and evidence in read-only mode.
- `/maestro:maestro-mode corrigir a duplicação de eventos` reproduces the defect before fixing it.
- `/maestro:maestro-mode refatorar o agendador preservando o comportamento` verifies the existing behavior before and after the structural change.
- `/maestro:maestro-mode executar de forma autônoma até o teste passar` follows an approved scope and a measurable stop condition.

The independent review of an implementation includes defensive security checks on the candidate diff.

## Use Maestro in Codex

Build the existing local installer, then install the full canonical skill tree and native wrapper agent into a trusted disposable target. Go 1.23+ is needed for development/build only.

```sh
cd /absolute/path/to/ai-plugins/runtime
go build -o /tmp/engineering .
/tmp/engineering install codex /absolute/path/to/ai-plugins /absolute/path/to/target
cd /absolute/path/to/target
codex
```

Invoke `$maestro-mode <goal>`. Windows: build to an engineering.exe path and invoke it from PowerShell with native paths. Use a fresh project for the local trial. The installer preserves user-owned files and stores its binary under `.agents/skills/maestro-mode/`. It installs the wrapper as a native .codex/agents/maestro-agent.toml and does not rewrite an unmanaged .codex/config.toml. Review any conflicting manually installed skills or old project configuration before retrying. Native agent tools and permissions depend on the installed Codex version and account.

## What is adapted

Read the [native provider bridge](plugins/maestro/skills/maestro-mode/references/provider-bridge.md). The 16 original playbooks and 20 principle skills remain in the port. The pinned inventory records which files include provider adaptations. Native metadata, the 3 external skills, and packaging are additions. The bridge translates native agents, model preferences, scoped transcript paths, todo lists, controls and looping. Missing cross-model panels, unavailable transcript sources and unsupported tools must be disclosed, not simulated. No automatic merge, deployment, destructive cleanup or permissions bypass.

Use `setup-maestro` to configure supported models; no Cursor-only model names are forced. Keep decisions and checkpoints local unless publishing is authorized. For the original Cursor usage and philosophy see the [upstream README](plugins/maestro/README.md).

## No-prose extension

Invoke `$no-prose` in Codex or `/maestro:no-prose` in Claude Code to audit agent-facing instructions, replace mechanically enforceable prose with executable checks, and evaluate remaining text through blinded A/B/C ablation. This is a local extension, not an upstream skill. It is explicitly invoked; it does not automatically prune instructions, run paid evaluations, or alter the pinned upstream inventory. The existing runtime provides reusable evaluation primitives, not a complete automated ablation harness. See [no-prose](plugins/maestro/skills/no-prose/SKILL.md).

## Validation

From runtime:

```sh
go run . validate ..
go vet ./...
go test -race -count=1 ./...
gofmt -l .
go test -count=1 -coverprofile=/tmp/pstack-coverage.out .
go run ./cmd/coveragegate -profile /tmp/pstack-coverage.out
```

Formatting output must be empty. The validator checks all 85 pinned upstream identities and the native wrapper mapping. This is offline structure/installation verification, not proof of provider behavior. Native installation and live acceptance remain required; see [port verification](docs/maestro-native-acceptance.md).
