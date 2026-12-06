# Samwise-inspired local code gardening

Use $samwise in Codex or /pstack:samwise in Claude Code for a scoped inspection. The provider bridge recommends this skill after a recurring defect is found in review or repair. No Grok account or external gardening service is required.

The first version provides manual orchestration guidance, a prevention contract and explicit evidence requirements. The runtime provides explicit PR discovery, persistent finding identities and an opt-in gardening gate. Semantic inspection and scheduler installation remain manual.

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

The existing manual scan can use engineering verify with an approved check configuration. PR discovery is available below; native semantic review and scheduler execution require local acceptance.

## PR discovery and periodic execution

Run `engineering garden-scan PROJECT OWNER/REPO --execute` with authenticated gh. This bounded read-only query reports open PRs whose base/head pair has not been acknowledged. Review the actual pinned diff through the Samwise skill; only after review, acknowledge it with `--ack NUMBER:BASE:HEAD`. A changed base or head returns to the queue. The local index contains identities, not diffs. The command never checks out or executes PR code and never calls a model. It does not itself perform semantic review.

For periodic execution, manually configure an OS scheduler (macOS launchd or Windows Task Scheduler) to run the absolute trusted engineering binary with the above arguments and a trusted project directory. Schedule an independent `engineering verify CONFIG --cwd PROJECT --execute --compact --fail-fast` job for reviewed repository checks. Use non-overlapping invocations, capture exit status and logs, and stop/remove the job when authorization ends. Never schedule on untrusted PR worktrees. No job is installed automatically. The PR discovery command has a 30-second query timeout and an exclusive local lock. The OS scheduler and its actual execution still require local verification.

## Reuse engineering-dotnet

Use a trusted checkout of leonardotomascostadasilva/engineering-dotnet. Its existing .engineering/checks.json defines restore, format, build and tests; run `engineering verify .engineering/checks.json --cwd . --execute --timeout 300 --compact --fail-fast` from that checkout. Reuse ENG0010 and its LayerDependencyAnalyzerTests for direct same-product references: Domain cannot depend on Infrastructure or entrypoints, Infrastructure may depend on Domain, and Api/Worker may depend on Domain and Infrastructure. The rule is opt-in through engineering_architecture_prefix. Do not duplicate the Roslyn analyzer in Go. For a permanent rule, approve actual failing and passing consumer fixture commands in garden.json, then run the candidate-bound gate. Analyzer unit tests alone do not constitute negative consumer build evidence. The existing analyzer project is not a published package; consumer wiring and real negative/positive .NET fixture execution remain acceptance work.

### Real consumer fixture (opt-in)

Build the existing analyzer from a trusted engineering-dotnet checkout using .NET 10:
    
    dotnet build src/Engineering.Analyzers/Engineering.Analyzers.csproj -c Release

From ai-plugins/runtime, set PSTACK_DOTNET_ANALYZER to the absolute path of that checkout's src/Engineering.Analyzers/bin/Release/netstandard2.0/Engineering.Analyzers.dll and run:

    go test -count=1 -v -run '^TestGardenDotnetConsumer$'

The integration test generates disposable SDK projects for Domain, Infrastructure, Api and Worker, enables ENG0010, builds clean references, introduces a forbidden Domain-to-Infrastructure reference, requires the actual ENG0010 build diagnostic and rebuilds the corrected fixture. It skips when not explicitly configured, and missing SDK or analyzer after opt-in fails. No model invocation. No change to engineering-dotnet is necessary because its existing analyzer is reused. This test must actually pass before claiming consumer acceptance.
