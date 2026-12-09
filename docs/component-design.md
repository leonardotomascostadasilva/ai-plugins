# Lean component design

Start with an observed failure or missing capability. Prefer fixing an existing component or a deterministic check. Add a skill for reusable knowledge; add an agent only for a distinct responsibility, context, permission boundary or independent judgment. Reuse agent instances before inventing roles.

Put mechanical checks in Go or existing project tools when they have a clear pass condition. Bind approved inputs to evidence and test rejected cases. Keep intent, tradeoffs and interpretation in the skills.

Use the templates in ../templates. Keep one job per component, one short description and a compact body. No personas, repeated workflow rules, speculative abstractions or preloaded skill catalogs. Put optional examples and domain detail in references/. Keep essential safety and acceptance gates in the active instructions.

Budget (whole file, including metadata, measured in words and Unicode characters, not tokens):
- Agent: 90 words / 800 characters.
- Skill: 130 words / 1100 characters.

An exception requires a reviewed policy change and evidence.

Review new components for overlap, minimal tools, output contract, failure case, and a positive/negative eval. A size check cannot measure semantic quality. Do not remove critical constraints just to pass a limit.

From runtime, run go run . validate .., go test ./... and go vet ./... before proposing a PR. Compare runtime quality and total tokens against a baseline separately.
