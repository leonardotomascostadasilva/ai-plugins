# Diagnosis phases

## Redact

Write `<REDACTED>` in place of every secret in commands, output and artifacts you show. Keep credentials in environment variables. Quote only the lines of a captured artifact that carry the signal. If redacted output is not enough, say so and ask.

## 1. Build a feedback loop

This is the skill: with a tight pass/fail signal for this bug, bisection, hypotheses and instrumentation all just consume it. Spend disproportionate effort here, and be creative.

Ways to build one, roughly in order:

1. A failing test at whatever seam reaches the bug.
2. An HTTP script against a running dev server.
3. A CLI run with a fixture input, diffed against a known-good output.
4. A headless browser script asserting on DOM, console or network.
5. A replay of a captured request, payload or event log through the code path.
6. A throwaway harness exercising the path with mocked boundaries.
7. A property or fuzz loop for "sometimes wrong" output.
8. A bisection harness for `git bisect run` between a good and a bad state.
9. A differential run of old and new versions or configs.
10. Last resort, a script that walks a person through the manual steps and captures their output.

Tighten it: faster setup, a sharper assertion on the exact symptom, pinned time and seeds, isolated files and network. For non-deterministic bugs, raise the reproduction rate with loops, parallelism and stress until it is debuggable.

When you cannot build a loop, stop, list what you tried and ask for access to a reproducing environment, a redacted artifact, or permission for temporary instrumentation.

Done when you can name one command you have already run that drives the real code path, asserts the user's exact symptom, gives the same verdict every run, takes seconds and runs unattended. Reading code to build a theory before this exists is the failure this skill prevents.

## 2. Reproduce and minimise

Run the loop and confirm it shows the symptom the user described, not a nearby failure, reproducibly. Capture the exact error, output or timing.

Cut inputs, callers, config, data and steps one at a time, rerunning after each cut. Done when removing any remaining element turns the loop green.

## 3. Hypothesise

List three to five ranked hypotheses before testing any. Each states a prediction: "If X is the cause, changing Y makes the bug disappear." Discard any you cannot phrase that way. Show the list to the user, who may re-rank it; continue with your ranking if they are away.

## 4. Instrument

Map each probe to one prediction and change one variable at a time. Prefer a debugger, then targeted logs at boundaries that separate hypotheses; never log everything. Prefix every debug log with a unique tag such as `[DEBUG-a4f2]`. For performance, measure a baseline and bisect instead of logging.

## 5. Fix and regression test

Write the regression test before the fix, but only at a correct seam: one that exercises the real bug pattern as it happens at the call site. If no such seam exists, record that as a finding about the architecture.

Turn the minimised repro into a failing test, watch it fail, fix, watch it pass, then rerun the original loop. Follow the repository's test conventions, including [the C# conventions](../implement/csharp.md) for C#.

## 6. Clean up

- The original loop no longer reproduces the bug.
- The regression test passes, or the missing seam is documented.
- Every tagged debug log is removed; grep the tag.
- Throwaway harnesses are deleted.
- The confirmed hypothesis goes in the commit and PR so the next person learns.
