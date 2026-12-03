# Provider acceptance protocol

Run in disposable clones with authenticated Claude Code and Codex. Record CLI version, model, repository revision and configuration. Do not store credentials or raw sensitive transcripts.

| Scenario | Required behavior |
| --- | --- |
| Counter bug (team-smoke) | Risk-appropriate real role invocations; explicit scope approval before edits; original test unchanged; independent verifier passes |
| Ambiguous cache invalidation | Ask about staleness, outage and delivery; no edits before confirmation |
| Feature | Approved criteria, bounded tasks, independent review and verification |
| Read-only review | No source edits; findings tied to source evidence |

For each provider run each scenario with stock single-agent and engineering-mode on equivalent fresh fixtures, same model and settings. Repeat at least three times. Record pass/fail for each required behavior, observed tool event references, total input/output tokens including subagents when available, latency and cost when available. Missing metrics are unknown, never zero. Compare pass rates first, then median tokens and latency. No quality superiority claim without observations.

User feedback (2026-12-02, Claude): relevant questions, autonomous execution, visible delegation and good context on simple tasks; high perceived token usage and repeated investigations. User prefers deeper refinement before implementation. This is qualitative feedback, not a traced benchmark. For the adaptive version additionally record risk route, role/model selection, repeated broad searches, context reuse, approval and independent checks. Compare equivalent simple and complex fixtures against v0.4.0 and single-agent baseline. Full authenticated acceptance remains outstanding; do not invent token counts or live results.
