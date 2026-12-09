# pstack upstream parity contract

Upstream: https://github.com/poteto/plugins/tree/74dd2291e8e37b12fd6dc49b2acbd655c6bdaf12/pstack
License: MIT, Lauren Tan; preserve the original copyright and license with substantial copied material. See [upstream notice](../third_party/pstack/LICENSE).

The target is a faithful provider-neutral port, not a shortened reimplementation. Keep the upstream workflows, named principles, role separation and decision gates. Adapt only provider-specific tools, paths, models and permissions. Do not require the Go scheduler or a second orchestrator for ordinary reasoning. Retain the existing Go runtime as optional local tooling for state, verification, evals and delivery, not as a substitute for the agent's workflow.

## Inventory and acceptance

The pinned upstream directory has 85 files: 34 skills (including 20 individual principles), 16 playbooks, 29 references, one wrapper agent, one shell script, and plugin metadata/support files. The complete pinned path list is in [upstream inventory](pstack-upstream-inventory.tsv). Inventory is not an implementation claim.

| Unit | Required behavior | Verification |
| --- | --- | --- |
| Entry and behavior | Preserve maestro-mode triggers, todo ordering, conditional routing, skip rationale and ownership. | Trace actual skill opens and task actions. |
| Principles | All 20 named leaf skills, including boundary, idempotence, type discipline, context and deletion. | All links resolve; observe a principle changing a decision. |
| Playbooks | All 16 original playbooks, including safe pause, pickup, forensic and visual workflows. | Route representative organic prompts; no redundant work on pickup. |
| Inquiry | how and why, including evidence sources and grounded synthesis. | Read-only diagnosis; distinguish unavailable integrations. |
| Design | architect, arena and interrogate, including distinct independent outputs and critique. | Isolated candidates, review, synthesis, actual evidence. |
| Adaptation | reflect, automate-me, figure-it-out, setup-maestro, show-me-your-work. | Real decision log, model configuration, reviewed learning without auto-promoting untrusted transcript content. |
| Craft | tdd, unslop, typescript-best-practices and language-specific engineering extensions only when useful. | Regression red/green, concise writing, language-specific checks. |
| Native agent | One pstack wrapper agent that actually reads the router; native delegation, no simulated agents. | Provider event traces. |
| External dependencies | Cursor-team-kit deslop/control-cli/control-ui; Cursor built-ins babysit/create-skill/loop; Task/model APIs. | Use supported equivalent or explicit capability limitation. No pretend execution. |
| Provider parity | Canonical shared content, minimal Claude Code and Codex adapters, scoped model configuration and isolated writable candidates. | Install in disposable projects on supported platforms, verify actual native dispatch. |
| Existing runtime | Preserve optional engineering CLI capabilities; replace redundant mandatory agent hierarchy only after migration. | Go tests, race, coverage, installer upgrade and user-file preservation. |
| Behavioral acceptance | Blinded comparison with matched model/configuration, actual outputs, evidence, errors, rework and reported usage. | Live provider runs authorized separately; record unknown metrics rather than fabricate parity. |

## Delivery order

1. Preserve the pinned upstream source and MIT notice. Port the full content into one canonical active pstack tree; keep upstream names. Do not ship duplicate active routers. The current reduced router draft is scaffolding, not the final release.
2. Adapt provider-specific invocation, role/model selection, scope-safe transcript paths, worktrees and control surfaces. Keep unsupported capabilities explicit and preserve external action approvals.
3. Install and validate all components in Claude Code and Codex; adjust existing compact-component budgets to the actual needs of the upstream workflow without silently removing its behavior. Migrate previously installed managed files safely, never delete user modifications.
4. Integrate optional Go checks, evidence, eval and existing scheduler; do not rebuild native functionality. Migrate callers before removing obsolete orchestration.
5. Run local offline validation; then authorized live evaluations for pickup, ambiguous feature, bug reproduction, architectural exploration, competing candidates, audit trail, review and token use. Require measured evidence before calling the port equivalent.

Plugin identity target: pstack. Preserve the familiar maestro-mode workflow name where native invocation allows it. The upstream Cursor plugin remains separately identifiable by its authorship and source; the port does not imply endorsement. C#/.NET rules are project-specific extensions, not replacements for upstream principles.

No automatic merge, publication, deployment or permission bypass. Preserve the currently working main branch until the complete candidate is validated.
