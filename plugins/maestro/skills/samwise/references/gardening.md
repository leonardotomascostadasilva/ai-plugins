# Code gardening contract

A local adaptation inspired by Samwise, not a port of the Grok Bot implementation.

1. Inspect an explicit repository snapshot. For PR work use the actual base/head and changed paths. Read-only whole-repository scans need explicit scope. Use existing build, test, lint and architecture checks first.
2. Reuse deslop and Thermos findings for the same snapshot; inspect actual evidence, not review labels. Distinguish introduced defects from unrelated existing debt. A single bug may justify a regression test, but do not invent broad rules from stylistic preferences.
3. Identify recurrence: use a stable key comprising rule family, normalized affected symbol or path and violation category. Do not include line numbers or secret-bearing excerpts in the key. In the current manual version, record keys in the review report; there is no persistent automated deduplication yet.
4. Choose prevention in this order when applicable: type/interface constraints, regression or architecture tests, existing analyzer/lint configuration, narrowly scoped custom checks, minimal human-facing documentation. Avoid introducing dependencies or custom analyzers without a demonstrated gap.
5. Prove the new protection: failing original/seeded defect, passing corrected fixture, representative valid case and existing gates. Keep protected regression fixtures unchanged during repair. Do not suppress warnings, weaken tests, loosen thresholds or rewrite policy to achieve a green result.
6. Record finding key, severity, path/symbol, root cause, evidence, protection path, negative and positive fixture results, and disposition (existing protection, fixed and verified, proposed, deferred, or blocked). Only claim fixed and verified with actual evidence. An exception needs justification and user approval, not a blanket suppression.
7. For shared .NET protections, propose a separate engineering-dotnet PR with compatible tooling and consumer adoption tests. Respect each project's architecture; Domain/Infrastructure/Api or Worker are examples, not inferred universal laws.
8. Keep findings and evidence compact and local. Open a bounded PR when authorized; never mutate unrelated projects, publish packages, schedule jobs or merge automatically.

Future runtime acceptance: persist deduplicated findings; enforce an approved prevention gate for recurring findings; support opt-in local periodic scan and new-PR trigger with budgets, safe retry and idempotency; prove activation on native Codex and Claude Code. Until implemented, the workflow is cooperative guidance, not a hard gate.
