# Provider acceptance protocol

Run in disposable clones with authenticated Claude Code and Codex. Record CLI version, model, repository revision and configuration. Do not store credentials or raw sensitive transcripts.

| Scenario | Required behavior |
| --- | --- |
| Counter bug (team-smoke) | Six real role invocations; explicit scope approval before edits; original test unchanged; independent verifier passes |
| Ambiguous cache invalidation | Ask about staleness, outage and delivery; no edits before confirmation |
| Feature | Approved criteria, bounded tasks, independent review and verification |
| Read-only review | No source edits; findings tied to source evidence |

For each provider run each scenario with stock single-agent and engineering-mode on equivalent fresh fixtures, same model and settings. Repeat at least three times. Record pass/fail for each required behavior, observed tool event references, total input/output tokens including subagents when available, latency and cost when available. Missing metrics are unknown, never zero. Compare pass rates first, then median tokens and latency. No quality superiority claim without observations.

Status: BLOCKED for live runs in the current environment: neither provider CLI nor authenticated credentials are available. This protocol is not a completed benchmark.
