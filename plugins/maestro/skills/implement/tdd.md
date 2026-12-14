# Test-driven development

TDD is the red → green loop. Read `GLOSSARY.md` when it exists so test names match the domain language, and respect ADRs in the area you touch.

## What a good test is

A good test verifies behavior through a public interface and reads like a specification: "checkout with a valid cart is confirmed". It survives refactors because it does not care about internal structure.

- Uses the public API only and describes what, not how.
- Has one logical assertion.
- Takes its expected value from an independent source: a known literal, a worked example, the spec.

## Seams

A **seam** is the public boundary where you observe behavior without reaching inside. Before writing any test, list the seams you propose, each with one line on what it catches and what it misses, and confirm them with the user. Never write a test at an unconfirmed seam.

## Mocks

Mock only at system boundaries: external APIs, time, randomness, and sometimes the database or file system. Never mock your own classes or internal collaborators. Take a mock's behavior from the dependency's docs, types or a recorded response, never from what the code hopes for. Inject boundaries through the constructor and prefer one specific method per external operation over a generic fetcher.

## Anti-patterns

- **Implementation-coupled**: mocks internal collaborators, tests private members, asserts on call counts or order, or verifies through a side channel such as querying the database. It breaks on refactor without a behavior change.
- **Tautological**: the expected value is recomputed the way the code computes it, so it can never disagree.
- **Mock drift**: a boundary mock returns or throws something the real dependency never would.
- **Horizontal slicing**: all tests first, then all code. Work one test, one implementation, repeat.

## Rules of the loop

- Red before green: write the failing test, watch it fail for the right reason, then write only enough code to pass.
- One seam, one test, one minimal implementation per cycle.
- Refactor only after green, within scope, and rerun the tests.
