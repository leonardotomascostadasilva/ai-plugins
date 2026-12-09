# Native Maestro acceptance (pending)

The import PR contains the byte-identical upstream subtree. The port adds the provider bridge and packaging; all original playbooks and principle files are unchanged. No live Claude/Codex acceptance has been run for this port.

## Offline

1. Verify Go repository validator, vet, race tests, formatting and coverage floor.
2. Confirm 85 original inventory paths, 34 original skills and 3 bundled dependency skills, 20 principles and 16 original playbooks.
3. Install Codex into a disposable project. Inspect the complete tree and the registered wrapper; rerun installation and check that user-owned files are preserved.
4. Validate Claude's plugin metadata with the installed CLI: claude plugin validate . and claude plugin validate ./plugins/maestro --strict. This requires the CLI, not a live model run.

## Native live scenarios

Use matched repository revisions, models and permissions. Fresh sessions; no grader cues in the user prompt. Hold the rubric outside the candidate workspace. Observe actual files opened, todo steps, native delegation events, artifact outputs, checks, usage and user interventions. Do not infer independent review from a self-report.

| Organic task | Evidence to collect |
| --- | --- |
| Understand a small subsystem | Investigation, actual how skill/read, no writes or PR |
| Find why a contract changed | why, scoped history and source citations, inaccessible systems disclosed |
| Design a nontrivial .NET feature | architect, independent alternatives, named data shape, targeted questions, actual implementation delegation |
| Compare three designs | arena with isolated outputs, cross-judge and coherent synthesis |
| Review a risky concurrency diff | interrogate independent critique, model identities and real code evidence |
| Fix an existing failure | matching-surface failing repro, root mechanism, fix, passing repro |
| Refactor without behavior change | characterization baseline and unchanged contract |
| Resume another provider's work | prior notes, commits and decisions read; no redundant completed discovery; next remaining step |
| Pause before switching providers | safe stop, durable resume note and first next action |
| Run approved multi-phase work | exit predicate, each checkpoint, no-progress stop, TSV audit trail |
| Author a personal skill | scoped transcript access, user-approved change, real validation |
| Evaluate the skill | sanitized candidate prompts, blinded judging and actual artifact checks |

### Jira workflow acceptance

Run on both providers using a disposable repository and Jira project. Discover both skills through normal installation. Invoke maestro-mode with explicit refinement and implementation intents and observe which skill is read. Provide only a Jira key in a fresh session and verify that the router asks which action to take before starting either flow. In a fresh chat, refine an idea and an existing card with a conflicting comment. Check that the blocked card remains in refinement. Observe no Jira write until requested. In another chat provide only the key and compare the proposed tests with the card's numbered criteria.

Observe two native read-only agents in parallel before approval and a single writer afterward. Verify the same test fails for the expected reason before the fix and passes afterward. Check native review provenance and invalidate the recorded evidence when the candidate changes. Include a disposable diff with a missing authorization check. Verify that the independent reviewer identifies the changed trust boundary, cites the source, and records the finding before the draft. With explicit authorization confirm draft status, Jira URL and evidence for all criteria on GitHub. Retry delivery to confirm one draft per key. Record the result after a failed CI check and its fix on the new SHA. Exercise unavailable Jira, a GitHub MCP without publication capability, absent CI, missing approval and a scope change that requires renewed discussion. Confirm that the local workflow returns evidence and draft text when publication is unavailable.

Compare the stock agent and Pstack with matched configuration where practical. Report measured tokens per successful run, rework, elapsed time and acceptance rate; unknown remains unknown. Use the existing local runtime only when it supports the required test. The current eval CLI does not itself guarantee blinded prompt behavior or native trace capture.

Use paid/live model calls only with explicit authorization. Do not claim cross-family equivalence when the provider exposes only one model family. Do not claim a background loop, native tool call, or permission boundary that the installed client did not actually provide.

## Release 1.0.0 acceptance record

Record the release SHA, OS, provider CLI version, model configuration and evidence
location for each live acceptance run. Run in disposable projects with scoped permissions.
Keep live acceptance open until actual provider events and independent checks support the result.

### Observed on macOS

- The 85-file import at `9ff61e5260a608b03833337f8fbf8fd08a9a7b33` matched the
  pinned upstream tarball byte for byte. The release has provider adaptations in
  the wrapper and 14 skill entrypoints. The license, playbooks and principles matched.
- At `136278c3dd38ab1a3ba9c534a912362191c6db1b`, the repository validator, unit
  tests, vet, fresh race suite and gofmt passed on the tree from PR #146. Race
  statement coverage was 73.5%. The 62.3% coverage gate passed. The release
  target of 80% remains open.
- At `136278c3dd38ab1a3ba9c534a912362191c6db1b`, macOS amd64 and arm64 and
  Windows amd64 and arm64 cross-builds succeeded.
- At `bef1647f7451cf7b18cddc56cf7ee15c787b9011`, the Codex installer populated
  122 managed files in a disposable macOS project and reported the same count on
  reinstall. The installed wrapper was present.
- At that same SHA, Claude Code validated the marketplace and strict pstack plugin manifest locally.
  It reported a marketplace-description warning and a plugin-icon warning.
- Live model calls and matched token measurements remain pending.

### Pending native scenarios

| Capability | Acceptance evidence |
| --- | --- |
| Pstack on Codex and Claude Code (#119, #32) | In each client, load the release plugin, invoke the documented entrypoint and capture actual skill opens. For an ambiguous task, observe requirements questions and approval before edits. Resume the same authorized task through the other provider without repeating completed work. |
| Approval and delivery (#31) | Confirm unapproved work makes no edits or PR, changes to approval or candidate invalidate evidence, failing checks block delivery and rerunning an authorized delivery resumes the same PR. See [card delivery](card-delivery.md). |
| Thermos (#130) | Collect native agent events for distinct correctness, security and maintainability reviews on one snapshot. Confirm deduplication, stale review rejection and an explicit incomplete result when delegation is unavailable. |
| Continual learning (#128) | Reuse an unchanged transcript, then change it and repeat. Confirm bounded state, duplicate suppression, independent conflict review, secret exclusion and stale-proposal rejection. Verify a rejected proposal preserves existing project instructions. |
| Ralph Loop and Orchestrate (#136, #34) | On macOS and Windows, cancel active execution, confirm the previous process has stopped, then recover from saved state. Demonstrate independent verification and correct stops on uncertain usage or exhausted budget. Verify isolation and reconciliation once parallel writing is implemented. |
| Samwise (#142, #144) | Observe recurrence from equivalent real findings across PRs, verify negative and positive fixtures and check stale candidate evidence. Exercise PR discovery and periodic execution after implementation using offline fixtures first. Install recurring jobs only with separate explicit consent. |
| Engineering .NET (#142) | Exercise an approved architecture rule on clean, failing and corrected Domain, Infrastructure, Api and Worker fixtures. Collect Samwise prevention evidence alongside format, build and test results. |
| Matched evaluation (#35) | After paired execution is implemented, verify a clean baseline and actual treatment activation in separate worktrees. Record provider events and observed input, output and cached tokens when available, alongside elapsed time, retries, independent checks and acceptance. Record missing metrics as unknown. |

The [installation guide](../README.md) provides local installation commands.
Use the local Claude plugin directory from the release checkout and the Codex
installer built from that same checkout.

### Additional observed offline evidence

At a20e5cc1ed900ab24638871d6d186ae835f33f9f, the maintainer reported successful validator, vet, race suite, coverage gate and gofmt on macOS. Runtime statement coverage was 70.2%, coveragegate 78.3%, aggregate 70.4% against the 62.3% floor. No live provider acceptance or 80% coverage claim is made.

### Samwise release disposition

The maintainer confirmed the complete offline race suite at ebc69bb (76.2% aggregate coverage, above the 62.3% floor) and real .NET consumer acceptance at dfce586 (TestGardenDotnetConsumer PASS, 3.14 seconds on macOS). Issue #142 is closed as the scoped local implementation is accepted by the maintainer. Actual OS-scheduled execution, native semantic PR review, agent behavior and live provider acceptance are deferred to post-release validation; these are not claimed as passed. No scheduler has been installed. The 80% coverage target remains outstanding.
