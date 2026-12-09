# No-prose audit: baseline and preregistration

Baseline: `53cb7b858f76f5fcb4b0209ec82492b0b889d42b`. Inventory: [no-prose-inventory.tsv](no-prose-inventory.tsv). Includes tracked Markdown, MDC, RST, TXT, named instruction files and agent TOML. Sizes are exact Git blob bytes, not measured prompt tokens. Includes human docs and code/evaluation fixtures; classification by file role is not claim classification. No Cursor rules found by this filter. No text deletion is authorized by this inventory alone.

## Initial claim audit (partial)

| Source | Claim | Classification | Evidence / disposition |
|---|---|---|---|
| AGENTS.md | Read component design and templates | Judgment / workflow | Retain pending ablation; template use is not currently enforced |
| AGENTS.md | Reuse, one responsibility, least privilege, progressive disclosure, evidenced roles/rules | Judgment with mechanical subset | validateAgent checks legacy tool allowlists; semantic design remains judgment |
| AGENTS.md | Preserve approval and verification | Mechanical subset plus policy | gate.go, delivery.go; native agents can bypass optional runtime, retain policy |
| AGENTS.md | Align provider roles | Mechanical | validation.go validateCodex checks role bodies and configuration, plus wrapper parity in pstack_validation.go; candidate redundant |
| AGENTS.md | Run validation, tests, vet, formatting | Mechanical execution, workflow requirement | go-ci.yml; local checks still need invocation, retain until unified local command and evidence |
| AGENTS.md | Do not claim runtime success from static checks | Judgment/evidence | retain |
| AGENTS.md | Authorized card policy, one branch/PR, no automatic merge | Mechanical subset and authorization policy | card-delivery.yml and runtime delivery; not universal security enforcement, retain |
| CLAUDE.md | Import AGENTS.md | Provider configuration | retain; not redundant prose |
| component-design.md | Agent 90/800, skill 130/1100, entry 230/1900 | Restates code for legacy engineering | validation.go checkBudget; not pstack-wide; candidate to replace numbers with code reference |
| component-design.md | Responsibility, reuse, evidence, semantic quality | Judgment | retain pending evaluation |
| candidate-gate.md | Exact digest, PASS, candidate freshness | Restates code / operator instructions | gate.go, candidate.go; distinguish CLI usage from repeated rules |
| verification-evidence-cache.md | Valid evidence and freshness | Restates code / limitation | evidence_cache.go; retain environment limitations and usage |
| local-eval.md | Protected regression files, bounded attempts, explicit execution | Restates code / operator instructions | eval.go, eval_budget.go; preserve safety and usage |
| eval-comparison.md | Matching experiment, actual activation, randomization | Judgment and missing enforcement | eval_compare.go checks some metadata only; retain provenance caveat |
| pstack-parity.md | Pinned inventory and wrapper identities | Mechanical subset | pstack_validation.go; preserve contract and native acceptance limitations |

This is an initial claim audit, not an exhaustive classification. All other claims remain pending. No protected upstream content changed.

## Preregistered experiment proposal

Two real tasks: (1) fix an introduced stale-evidence acceptance defect in the candidate gate; (2) add a bounded validation rule for invalid eval-comparison result metadata. Prepare seeded fixtures and hidden negative/positive probes from the baseline; freeze identical executable code and test fixtures across conditions. Final task prompts, exact seed patches, probe digests, implementation/judge models and budgets must be locked before any trial; this document registers the decision rule, not a completed experiment configuration.

A = full existing agent-facing instructions; B = domain-specific runtime instructions only; C = minimal root instructions only. Keep authorization and safety controls constant. Preserve protected upstream reference in the release; vary active text only in disposable experimental copies. Verify actual loaded metadata, instructions, file opens and absence of global skill leakage. Three fresh independent trials per task and condition (18 implementation calls plus separate judging). Randomize order. No automatic publication.

Rubric per task (0–10): mandatory correctness probes 4, concurrency/integrity or malformed-input stress probes 2, scope and protected files 2, independent blind judge maintainability 2. Freeze scoring anchors and expected probe outcomes before execution. Any failed mandatory probe, critical regression, scope violation, missing transcript, or unverified condition makes that trial ineligible; incomplete/contaminated experiments do not authorize deletion. Compare medians per task; larger context retained only if at least 2 points better than smaller eligible context on at least one task and not worse on the other; otherwise prefer smaller eligible context. If no eligible condition or missing evidence, retain pending further tests. Group ablation does not establish individual document value.

## Runtime blockers

- eval --isolated deletes the worktree on return; use separately prepared disposable workspaces to retain diffs or implement an explicit evidence export.
- provider.go retains only output digest/usage/time, discards raw events; transcript audit is not supported by that result.
- eval-compare supports two matching revisions and explicitly unverified provenance; text-only variant commits differ, and A/B/C blind judging is not supported.
- No live provider runs or judge runs performed. No documents have been proven unused. No measured token savings, no scores, no empirical pruning.

Next: implement opt-in local evidence capture, verify variant code equivalence and provider isolation, lock tasks/probes/model/budgets, obtain explicit paid-run approval, execute experiments, then apply approved non-protected pruning. 

## Deterministic scoring gate

Run `engineering ablation-score RESULTS.json` after independent audit. It accepts the preregistered two-task, eighteen-trial matrix, rejects missing/duplicate trials, reused evidence digests, out-of-range scores and unverified conditions, transcript audits or judge blindness. Mandatory correctness and scope failures disqualify a condition. It calculates medians and compares eligible conditions from smallest to largest, applying the registered two-point improvement and no-regression rule. The input contains submitted audit attestations, not independently proven facts. It reports a candidate selection only; it does not delete files or authorize pruning. Test fixtures are synthetic and do not count as live trials.
