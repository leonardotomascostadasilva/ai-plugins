# Deslop

Apply to the changed diff before final independent review and verification, not to the whole repository.

- Remove dead code, duplicate logic, speculative abstractions, redundant comments and wrappers with no useful boundary.
- Prefer existing types, libraries and conventions. Clarify names, narrow mutable state and keep error handling at the correct boundary.
- Inspect affected callers and tests before deleting or simplifying. Preserve observable behavior and intentional contracts.
- Use configured formatters and analyzers; do not suppress findings, weaken tests or expand scope to obtain a pass.
- Fix concrete in-scope findings, then register and verify the resulting candidate. If independent review changes the patch, reverify it. Report unresolved findings and why they remain.

Reuse the existing execution adapter's review and verification steps. No extra agent or separate full-repository audit is required.
