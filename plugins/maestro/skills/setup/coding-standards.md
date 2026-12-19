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

Review runs them with `$MAESTRO_BASE`, the commit the change starts from, and two files in the environment: `$MAESTRO_DIFF`, the review packet (commit list and unified diff, untracked files included), and `$MAESTRO_CHANGED`, one added or modified path per line, relative to the root (deleted files are left out). Both cover the whole change since the review's fixed point, follow-ups included. Checking only what the change adds keeps old violations from failing every review. Prefer the repository's own linter, or `ast-grep`/`semgrep` with a rule file under `docs/agents/`, to a regex. For a forbidden pattern, expect `exit: 1` from `grep`: no match is a pass, while a missing file (exit 2) stays open instead of passing. Never negate a command with `!`, which turns an error into a pass. Leave a rule without a check when only a person can judge it.

### Mutation testing

A test rule such as T1 says the tests must catch a broken change; a reviewer can only guess whether they do. Mutation testing decides it: a tool breaks the changed code in small ways (`>` into `>=`, a return value into a constant) and reports each mutant the tests still pass. Run it on the change only, since a whole-project run takes far too long for a review. It covers only part of a test rule, so name the check `partial`, give it a long `timeout`, and offer it only when the repository's stack has a tool below that the user agrees to install. These recipes were run against real projects:

```text
# Go: gremlins
id: t1-partial-mutants
run: gremlins unleash --diff "$MAESTRO_BASE" --threshold-efficacy 90 -S lt ./...
timeout: 900

# Rust: cargo-mutants
id: t1-partial-mutants
run: cargo mutants --in-diff "$MAESTRO_DIFF" --output "$(git rev-parse --git-dir)"
timeout: 900

# Python: mutmut 3, with source_paths set under [tool.mutmut] and mutants/ in .gitignore;
# the changed modules, in a src/ or flat layout, minus tests; mutants/ is cleared so old results never count
id: t1-partial-mutants
run: mods=$(grep -E '\.py$' "$MAESTRO_CHANGED" | grep -vE '(^|/)(tests?/|test_[^/]*$|[^/]*_test\.py$|conftest\.py$)' | sed 's#^src/##; s#\.py$##; s#/__init__$##' | tr / . | sed 's/$/.*/'); [ -z "$mods" ] || { rm -rf mutants && mutmut run $mods && mutmut results; }
absent: survived
absent: no tests
timeout: 900
```

Each prints the surviving mutants with their file and line, and fails the check when one survives: gremlins exits 10 under the efficacy threshold, cargo-mutants exits 2 on a missed mutant, and mutmut exits 0, so its check reads the results instead. A missing tool exits 127, which leaves the check open rather than passing it. Some mutants change nothing a test could see (a buffer's initial size, an equivalent comparison), so for gremlins agree a threshold below 100 with the user rather than chasing them. For another stack, use its tool's own diff or file scoping in the same way (Stryker for JavaScript and .NET, PIT for the JVM), and confirm on a weak test that a surviving mutant fails the check before you rely on it.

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
