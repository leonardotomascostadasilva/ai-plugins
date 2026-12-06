# AI Plugins · pstack

A faithful port of Lauren Tan's [pstack](https://github.com/poteto/plugins/tree/74dd2291e8e37b12fd6dc49b2acbd655c6bdaf12/pstack), for Claude Code and Codex. The original structure, 34 skills, 20 principle skills, 16 playbooks, 29 references, wrapper agent and decision-log helper are retained. See [upstream parity contract](docs/pstack-parity.md), [pinned inventory](docs/pstack-upstream-inventory.tsv) and [MIT license](plugins/pstack/LICENSE).

The three control/deslop skills from cursor-team-kit are bundled under [their own MIT license](plugins/pstack/LICENSE.cursor-team-kit). The old engineering plugin remains available separately for existing callers; pstack never requires its orchestration. The Go runtime is optional local tooling.

## Use pstack in Claude Code

From a disposable application directory, using a trusted local clone:

```sh
claude --plugin-dir /absolute/path/to/ai-plugins/plugins/pstack
```

Then invoke `/pstack:poteto-mode <goal>`. Standalone skills retain the original names (for example `/pstack:arena`, `/pstack:how` and `/pstack:setup-pstack`). Install from the marketplace after the port is validated and merged:

```text
/plugin marketplace add leonardotomascostadasilva/ai-plugins
/plugin install pstack@ai-plugins
```

## Use pstack in Codex

Build the existing local installer, then install the full canonical skill tree and native wrapper agent into a trusted disposable target. Go 1.23+ is needed for development/build only.

```sh
cd /absolute/path/to/ai-plugins/runtime
go build -o /tmp/engineering .
/tmp/engineering install codex /absolute/path/to/ai-plugins /absolute/path/to/target
cd /absolute/path/to/target
codex
```

Invoke `$poteto-mode <goal>`. Windows: build to an engineering.exe path and invoke it from PowerShell with native paths. The installer preserves user-owned files; it only retires unchanged files recorded by an older managed installation, and refuses changed legacy files. It installs the wrapper as a native .codex/agents/poteto-agent.toml and does not rewrite an unmanaged .codex/config.toml. Review any conflicting manually installed skills or old project configuration before retrying. Native agent tools and permissions depend on the installed Codex version and account.

## What is adapted

Read the [native provider bridge](plugins/pstack/skills/poteto-mode/references/provider-bridge.md). All 16 original playbooks and all 20 principle skills remain unchanged. The 14 operational skill entrypoints and the wrapper agent receive a provider-bridge overlay. Native metadata, the 3 external skills, and packaging are additions. The bridge translates native agents, model preferences, scoped transcript paths, todo lists, controls and looping. Missing cross-model panels, unavailable transcript sources and unsupported tools must be disclosed, not simulated. No automatic merge, deployment, destructive cleanup or permissions bypass.

Use `setup-pstack` to configure supported models; no Cursor-only model names are forced. Keep decisions and checkpoints local unless publishing is authorized. For the original Cursor usage and philosophy see the [upstream README](plugins/pstack/README.md).

## No-prose extension

Invoke `$no-prose` in Codex or `/pstack:no-prose` in Claude Code to audit agent-facing instructions, replace mechanically enforceable prose with executable checks, and evaluate remaining text through blinded A/B/C ablation. This is a local extension, not an upstream skill. It is explicitly invoked; it does not automatically prune instructions, run paid evaluations, or alter the pinned upstream inventory. The existing runtime provides reusable evaluation primitives, not a complete automated ablation harness. See [no-prose](plugins/pstack/skills/no-prose/SKILL.md).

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

Formatting output must be empty. The validator checks all 85 pinned upstream identities and the native wrapper mapping. This is offline structure/installation verification, not proof of provider behavior. Native installation and live acceptance remain required; see [port verification](docs/pstack-native-acceptance.md).

The prior README is available as [legacy engineering guide](docs/legacy-engineering.md); its relative paths were written for the repository root and legacy commands are not the pstack flow. Runtime documentation remains under docs/.
