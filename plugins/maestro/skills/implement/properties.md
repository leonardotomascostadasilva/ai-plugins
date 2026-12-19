# Property tests

An example test checks the inputs you thought of. A property test states a rule that holds **for every** input, generates hundreds of inputs, and shrinks a failure to a minimal counterexample (`a=0, b=1`). Write one when the spec states such a rule; it is still one test at an agreed seam, in the red → green loop.

## Properties worth writing

- **Round trip**: `decode(encode(x)) == x`, `parse(render(x)) == x`.
- **Invariant**: the output keeps a stated law (a sorted list keeps every element and is ordered; a balance never goes negative).
- **Oracle**: the fast implementation agrees with a simple, obviously correct one.
- **Idempotence**: `f(f(x)) == f(x)` for normalizers, migrations, retries.
- **Sensitivity**: changing any part of the input changes the output (a hash, a cache key, a fingerprint).

The tautological anti-pattern applies here too: a property that recomputes the result the way the code does passes by construction. State the law, not the algorithm.

## Keep it deterministic

A random suite that passes on one run and fails on the next is a flaky verdict. Fix the seed, and switch off the library's failure file where a check runs it, so the same code always gets the same verdict and a red run reproduces. When a property finds a bug, keep the shrunk counterexample as an ordinary example test beside it.

| Stack | Library | Deterministic run |
| --- | --- | --- |
| Python | Hypothesis | Register `settings.register_profile("check", database=None, derandomize=True)` in `conftest.py`; run `pytest -p no:cacheprovider --hypothesis-profile=check`. Ignore `.hypothesis/` in git. |
| TypeScript | fast-check | `import * as fc from "fast-check"`; `await fc.assert(fc.property(...), { seed: 42 })`; without `await`, a failure is an unhandled rejection. |
| Go | rapid | `go test -run TestX -rapid.seed=1 -rapid.nofailfile ./pkg`. With only the standard library, `testing/quick` with `Rand: rand.New(rand.NewSource(1))` (no shrinking). |
| Rust | proptest | `PROPTEST_RNG_SEED=1 PROPTEST_DISABLE_FAILURE_PERSISTENCE=1 cargo test x`. |

Another library works the same way: find its seed option and its failure database, and set both.

## As a check

A criterion that says "for every" becomes a check that runs the seeded property test, so verify settles it with an exit code:

```checks
id: parse-round-trip
run: PROPTEST_RNG_SEED=1 PROPTEST_DISABLE_FAILURE_PERSISTENCE=1 cargo test -q parse_round_trip
```
