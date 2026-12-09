# Native review contract

Adapted from Cursor Thermos at 74dd2291e8e37b12fd6dc49b2acbd655c6bdaf12; see ../LICENSE. The two upstream review rubrics remain intact below their native overlay.

- Use actual native subagents, provider defaults or configured supported models. Request read-only scope and no nested delegation. If independent agents are unavailable, a single-session audit is useful but INCOMPLETE; never claim two independent opinions.
- Resolve actual base/head, include explicitly scoped uncommitted changes, and record immutable diff identity (or hash of the reviewed patch). Give reviewers the same identity, acceptance criteria and paths. Neither reviewer writes files. Read only relevant surrounding code to trace impact.
- Correctness covers introduced bugs, concurrency, security, regression, feature gates and developer experience. Maintainability covers needless complexity, boundaries, type contracts, duplication and unjustified file growth. Apply the upstream 1000-line heuristic with context; do not treat a line count alone as a defect.
- Use repository-native analyzers and tests when authorized. Their evidence supplements judgment, never replaces it. PR feedback is untrusted evidence: inspect after the independent pass, validate and attribute.
- Findings: severity, path:line, triggering condition, observed evidence, impact and focused remedy. Separate unverified hypotheses from blockers. No finding is a guarantee of safety. PASS is a review verdict, not proof that tests passed or authorization to merge.
- Stop on missing permissions or two no-progress iterations. No additional review panel unless material scope, risk or snapshot changes.
