# Coding standards

Seed for the `## Coding standards` section of the consumer repo's `AGENTS.md`. The review skill's Standards axis cites these rules by ID, so keep each one short, checkable and numbered.

## What goes in

Team decisions a reviewer would reject a PR over and that no tool enforces:

- **Architecture**: layers, who may call whom, where business rules live
- **Errors**: how failures are returned, logged or propagated
- **Names**: domain vocabulary (defer to `GLOSSARY.md` when it exists), naming conventions
- **Tests**: what every behaviour change must carry, test seams, what may be mocked
- **Forbidden**: things never allowed in the code
- **Changelog**: when and where `CHANGELOG.md` gets an entry, if the repo keeps one

## What stays out

- Formatting, imports and anything a linter or formatter already enforces
- Generic advice ("clean code", "SOLID"): the review's smell baseline covers it, and it can't be checked
- The text of an ADR: point to it (`follow ADR-0004`) instead of copying it

## Enforce what a command can check

A rule a command can decide costs no review tokens and never depends on a reviewer noticing it. For each confirmed rule that a command can check on the changed code (a forbidden pattern, a layer importing another, a change with no test file in it), add a check to `docs/agents/standards.md`, in the format of the tickets' `checks` blocks. The check's `id` is the rule's ID in lowercase, a hyphen and a name (`x1-no-secrets`, never `x1no-secrets`, which X10 would share), so review reports it as that rule. A check that covers the whole rule settles it, and the Standards reviewer skips that rule. When a command can decide only part of a rule, write `partial` after the rule's ID (`x1-partial-api-keys`): its violations are still reported, but the reviewer still judges the rule.

```checks
id: x1-no-secrets
run: grep -nE '^\+([^+].*)?(Password|ConnectionString|ApiKey) *=' "$MAESTRO_DIFF"
exit: 1

id: t1-tests-change
run: grep -E '^tests/' "$MAESTRO_CHANGED"
```

Review runs them with two files in the environment: `$MAESTRO_DIFF`, the review packet (commit list and unified diff, untracked files included), and `$MAESTRO_CHANGED`, one added or modified path per line, relative to the root (deleted files are left out). Both cover the whole change since the review's fixed point, follow-ups included. Checking only what the change adds keeps old violations from failing every review. Prefer the repository's own linter, or `ast-grep`/`semgrep` with a rule file under `docs/agents/`, to a regex. For a forbidden pattern, expect `exit: 1` from `grep`: no match is a pass, while a missing file (exit 2) stays open instead of passing. Never negate a command with `!`, which turns an error into a pass. Leave a rule without a check when only a person can judge it.

Show the checks with the rules. Once the user confirms them, write the file and, with `maestro` on PATH, run `maestro check --approve docs/agents/standards.md`. Each clone approves once; a changed check needs approval again.

## Drafting

Draft rules only from evidence found while exploring: ADRs under `docs/adr/` that constrain how code is written, an existing `CONTRIBUTING.md` or `CODING_STANDARDS.md`, the `CHANGELOG.md` format, and conventions the code already follows consistently. Start with 8 to 15 rules. Write only the rules the user confirms. Rules may be in any language, but keep the heading `## Coding standards` and the ID prefixes in English: review and re-runs of setup find the section by that heading.

If the user confirms none, write the section with its one-line intro and no rules; the review then relies on the ADRs and the smell baseline.

## Template

```markdown
## Coding standards

Rules the review cites by ID. Add one whenever the same fix is requested twice.

### Architecture
- A1. Handlers only orchestrate; business rules live in `Domain/`.
- A2. Architectural decisions follow `docs/adr/`; contradicting one needs a new ADR.

### Errors
- E1. Business failures return `Result<T>`; exceptions are for the unexpected.

### Names
- N1. Use the domain terms from `GLOSSARY.md`; no synonyms.

### Tests
- T1. Every behaviour change comes with a test that failed before it.
- T2. Test through the public interface; mock only external boundaries.

### Forbidden
- X1. No secrets, API keys or connection strings in code.

### Changelog
- C1. User-visible changes add an entry under `Unreleased` in `CHANGELOG.md`.
```

The rules above are examples of shape, not defaults: replace them with the repo's own.
