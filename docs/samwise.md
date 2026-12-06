# Samwise-inspired local code gardening

Use $samwise in Codex or /pstack:samwise in Claude Code for a scoped inspection. The provider bridge recommends this skill after a recurring defect is found in review or repair. No Grok account or external gardening service is required.

The first version provides manual orchestration guidance, a prevention contract and explicit evidence requirements. It does not automatically detect new pull requests, schedule jobs, persist finding identities, enforce a gardening gate or update engineering-dotnet.

Acceptance cases:
- Repeated architecture violation produces one focused executable rule, not multiple prose instructions.
- Seeded violation fails; clean and corrected fixtures pass.
- Existing equivalent protection is reused.
- Existing unrelated debt is not silently rewritten.
- Unknown or missing verification remains unverified.
- No provider invocation, publication or scheduling occurs without authorization.

Issue #142 tracks deterministic recurrence tracking, CI integration and opt-in periodic execution. No automatic jobs are active.

## Deterministic prevention gate

For a task that introduces a permanent prevention rule, prepare a reviewed garden.json with a rules array: each rule has key, negative (name and argv), negative_exit (the expected nonzero exit code), and positive (name and argv). Use a real negative fixture and a clean fixture, not arbitrary exit commands. Include Gardening-SHA256: <sha256 of exact config bytes> in the approved run spec before approval. After candidate and review, execute engineering garden PROJECT RUN CONFIG --execute, then the existing strict gate and delivery. The runtime blocks publication on absent or stale gardening evidence when the approved spec contains this policy. Legacy runs without the policy remain compatible. The ledger under .engineering/runs/garden-ledger.json tracks distinct candidate snapshots per key and latest pass status; it does not independently detect semantic recurrence. Do not commit local runtime state. Commands are trusted and explicitly authorized, not sandboxed. The runtime checks expected exit codes but cannot prove the fixture actually represents the defect; reviewers must verify that.

The existing manual scan can use engineering verify with an approved check configuration. Automated PR discovery, periodic scheduling, native behavior and reusable .NET analyzers are separate work.

## PR discovery and periodic execution

Run `engineering garden-scan PROJECT OWNER/REPO --execute` with authenticated gh. This bounded read-only query reports open PRs whose base/head pair has not been acknowledged. Review the actual pinned diff through the Samwise skill; only after review, acknowledge it with `--ack NUMBER:BASE:HEAD`. A changed base or head returns to the queue. The local index contains identities, not diffs. The command never checks out or executes PR code and never calls a model. It does not itself perform semantic review.

For periodic execution, manually configure an OS scheduler (macOS launchd or Windows Task Scheduler) to run the absolute trusted engineering binary with the above arguments and a trusted project directory. Schedule an independent `engineering verify CONFIG --cwd PROJECT --execute --compact --fail-fast` job for reviewed repository checks. Use non-overlapping invocations, capture exit status and logs, and stop/remove the job when authorization ends. Never schedule on untrusted PR worktrees. No job is installed automatically. The PR discovery command has a 30-second query timeout and an exclusive local lock. The OS scheduler and its actual execution still require local verification.
