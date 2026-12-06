---
name: samwise
description: Inspect repository changes for recurring code-quality defects and turn verified fixes into executable prevention.
disable-model-invocation: true
---

# Samwise

Read the native provider bridge and references/gardening.md. Use the agreed repository, base and head. Start with existing deterministic checks and changed paths; do not rescan unrelated history or repeat an equivalent Thermos review.

For each evidence-backed recurring defect, identify its root cause, existing protection and smallest permanent remedy. Prefer a regression test, architecture test, type constraint, analyzer or lint over another prose instruction. Reuse canonical project tooling. If the defect is already prevented, reference the existing rule rather than duplicating it.

For authorized fixes, prove the proposed protection detects the original defect and accepts a clean fixture. Run relevant existing gates without weakening them. Keep cross-project rules in a separate approved PR. Record a compact finding and disposition; do not claim enforcement unless a real check runs.

Return prioritized findings, protections added or proposed, test evidence, and unresolved blockers. Open a focused PR only with authorization; never merge implicitly. Periodic scans and provider calls require separate opt-in. No automatic scheduler is installed.

When a prevention rule is in scope, add its reviewed configuration digest as Gardening-SHA256 in the spec before approval. After candidate review, run engineering garden PROJECT RUN CONFIG --execute using the approved commands. The existing delivery command requires matching gardening evidence for opted-in runs. Do not add or change approved policy silently.

For authorized PR discovery use engineering garden-scan PROJECT OWNER/REPO --execute. Review each reported immutable base/head pair and acknowledge only after inspection. Changed pairs reappear. Never execute an untrusted PR checkout. See docs/samwise.md for opt-in external scheduling; no automatic job is installed.
