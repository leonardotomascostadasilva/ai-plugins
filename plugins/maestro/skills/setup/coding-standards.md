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
- X1. No secrets or connection strings in code.

### Changelog
- C1. User-visible changes add an entry under `Unreleased` in `CHANGELOG.md`.
```

The rules above are examples of shape, not defaults: replace them with the repo's own.
