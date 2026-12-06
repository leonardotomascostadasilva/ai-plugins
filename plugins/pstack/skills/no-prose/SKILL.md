---
name: no-prose
description: Audit agent-facing context, replace enforceable prose with executable guarantees, and retain instructions only after blinded ablation evidence.
disable-model-invocation: true
---

# No-prose

Audit all unstructured agent-facing text in this repository (AGENTS.md, CLAUDE.md, skills, Cursor rules, architecture documents, and specifications). Replace as much of it as possible with executable code, types, lints, and tests. Then prove empirically which remaining instructions earn their place in the context window.

## 1. Inventory

List every agent-facing document, rule, and skill file, including its size in bytes. Classify each claim into one of three categories:

- **Redundant:** Restates information already expressed by code or types. Delete it.
- **Mechanically enforceable:** Convert it into a linter, compiler check, typed API, architecture rule, or automated test, then delete the prose.
- **Irreducible judgment:** Cannot be reliably enforced mechanically. Candidate for retention, only if concise and empirically justified.

Record the file and claim location, supporting evidence, classification and proposed disposition. Distinguish agent-facing instructions from documentation needed by human readers.

## 2. Prune and enforce

- Move mechanically enforceable rules into executable checks before removing their textual equivalents.
- Integrate those checks into the existing local verification and CI pipelines.
- Verify that each new check rejects an actual violation and accepts valid implementations.
- Delete obsolete, redundant, and duplicated instructions.
- Reduce root instructions to decisions and constraints that automated checks cannot reliably enforce.
- Never weaken existing checks, security boundaries, or acceptance criteria to justify removing instructions.

Prepare changes in an isolated workspace. Preserve the original baseline and record approval before applying deletion to the target branch.

## 3. Run a blinded ablation evaluation

Before retaining any remaining instructions or skills:

- Select one or two representative real tasks from this repository, with an objective scoring rubric and independent stress tests.
- Pre-register a pruning rule before executing the experiment. For example, discard the larger text set unless its median score exceeds the smaller set by at least two points on a ten-point scale.
- Run three fresh, isolated, independent replicates per task and condition using clean commits that differ only in the agent-facing text under evaluation.

### Experimental conditions

- **A:** Full existing instructions and skills.
- **B:** Domain-specific instructions only.
- **C:** Minimal root instructions, with no additional skills or documentation.

Freeze the original text before pruning. Use the same executable enforcement baseline in every condition so that the experiment measures text rather than code changes. Keep all required safety and authorization controls constant.

### Experimental controls

- Keep the implementation model, tools, permissions, token budget, source code, dependencies, and task prompts identical across conditions.
- Use isolated worktrees and fresh sessions.
- Prevent cross-condition contamination through shared memory, transcripts, generated artifacts, or cached context. Verify actual provider instruction loading and disable extra skills in C.
- Keep evaluation rubrics and hidden probe tests outside the implementation workspace.
- Audit transcripts for information leakage. Distinguish files actually opened from instructions merely available in the system prompt or workspace.
- Blind all evaluation artifacts by removing condition labels, branch names, commit SHAs, and identifying annotations.
- Evaluate only anonymized diffs and generated artifacts using a separate judge model and independent automated probe tests.
- Record input tokens, output tokens, cached tokens when available, execution time, retries, test results, and acceptance scores.
- Treat missing evidence as unknown, never as success.

Pre-register mandatory test and critical-regression gates, scoring, tie handling, and treatment of failed, contaminated or incomplete trials. Do not infer that an unopened file had no influence if the provider injected its contents or metadata.

## 4. Report and prune

Present:

- The complete inventory and classification of agent-facing text.
- Original and remaining context sizes in bytes and estimated tokens.
- Executable protections introduced.
- Per-condition and per-replicate evaluation scores.
- Median scores, token consumption, execution time, and acceptance rates.
- Documents and skills that were never opened.
- Evidence of where additional instructions improved or degraded outcomes.
- The pruning decision based on the pre-registered rule.

Delete instructions and skills that fail the retention rule only within the approved scope. Prefer the smaller context when results are equivalent. Preserve critical instructions when evidence is inconclusive. Group-level ablation does not prove an individual document is useless; use targeted follow-up ablation when individual attribution matters.

Convert recurring failure modes into executable tests, lints, types, or structural constraints rather than adding more prose.

## Constraints

- Reuse existing tooling before introducing new abstractions or frameworks.
- Preserve behavior, public contracts, and security boundaries.
- Do not fabricate evaluations, transcript evidence, or test results.
- Do not execute paid model evaluations without explicit authorization.
- Do not modify protected upstream reference files. When auditing pstack itself, evaluate alternative text in disposable experimental copies and preserve the pinned upstream inventory.
- Do not merge or publish changes without authorization.

Read the native provider bridge before using native delegation or provider-specific tools. Reuse the existing eval and eval-compare runtime commands where their capabilities match the experiment. They do not by themselves implement the complete blinded ablation protocol, transcript auditing, or independent judging. If required capabilities are unavailable, report the missing evidence and stop before evidence-dependent pruning. Do not substitute fabricated traces, self-judging, or simulated provider calls.

**The goal is not less documentation. The goal is less unproven agent-facing context and stronger executable guarantees.**

Every retained instruction must earn its place through evidence.
