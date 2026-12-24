---
name: implement
description: Implement a change test-first, in simple C#, and stop before the commit for the user to review. Use after refine or on a direct request to implement, in English or Portuguese ("implement", "implementar", "pode implementar", "implementa o .scratch/refine-...").
---

Implement what was decided in this conversation or in the `.scratch/refine-<slug>.md` the user names; with neither, the request itself. Change nothing else. Do not narrate the work. Talk in the user's language.

Decisions made in refine win, then the project's `CLAUDE.md`, then the rules below.

## Ask early

Before the first test, compare the decisions and these rules with the code you will touch. Always ask the user, with `AskUserQuestion`, never choose for them, when:

- the project's style conflicts with these rules and nobody decided which one holds;
- a decision is missing or will not work.

Also confirm where to test, unless it was already agreed: list the public methods you will test, each with one line on what its tests catch and what they miss. Write no test outside the agreed list.

Ask everything in one go, then work to the end without stopping. If one of the two cases above only shows up midway, stop and ask then.

Then read [examples.md](examples.md), good and bad code and tests, once.

## Loop

Work in **vertical slices**: one test → one implementation → repeat. Each test is a **tracer bullet** that responds to what the last cycle taught you. Never write a second test before the current one passes. In each cycle:

1. **Red:** write one test and run only it. It must fail for the right reason.
2. **Green:** write the least code that passes, anticipating nothing, and run only that test again.
3. **Next:** choose the next test from what this cycle showed. Stop when every agreed behaviour has passed.

No refactoring inside the loop. Keep the test output quiet.

At the end, run the whole suite once. If something breaks, fix it, rerun only the failing tests, then the suite one last time. Fix the code, not the test, unless the test contradicts what was decided. Leave failures that are not from this change and report them.

## Code

- No private method with a single caller, however long the method gets: keep it inline.
- A design pattern only when it leaves the code simpler. Say why at the end.
- No comments.

## Tests

- Propose testing everything that a unit test can check, in every layer. What needs the real thing, such as SQL against a database, stays out: report it at the end.
- One test class per production class, in one file: `OrderService.cs` → `OrderServiceTests.cs`. Look for the existing file and add to it before creating one. Never create another test class for the same class, such as by method, scenario or CsCheck, nor any other file in the test project.
- Every `[Fact]` and `[Theory]` builds its whole arrange. Share nothing: no fields, constructor setup, fixtures, builders or helpers.
- Split every test with `//Arrange`, `//Act` and `//Assert`. No other comments.
- Mock only the boundaries: repository, gateway, HTTP, time. Never the service: a controller test uses the real one.
- Mock with the library the project uses; with none, NSubstitute.
- Add a CsCheck property test when a rule has an invariant (a discount never makes the total negative). Ask before adding the package.

## Test anti-patterns

Check every test against these before moving on:

- **Implementation-coupled:** tests a private method, or checks through a side channel instead of the public method. The tell: a refactor breaks the test and the behaviour did not change.
- **Tautological:** recomputes the expected value the way the code does, so it can never fail. Use a known literal, a worked example or the card.
- **Mock drift:** the mock returns or throws something the real dependency never would. Take it from the dependency's docs, types or a real response.
- **Horizontal slicing:** all the tests first, then all the code. The tests check imagined behaviour.

## End

Do not commit. Finish in a few lines: what works now, the suite's result, what a unit test could not check, and anything open.

When the user corrected you, propose a one-line rule and ask where it goes. Add nothing without a yes, and skip one-off exceptions:

- **Only this project:** its `CLAUDE.md`. If the rule is already there, point to `/maestro:correct` instead.
- **Every project:** ask to open a pull request in `leonardotomascostadasilva/ai-plugins`. Work in a separate clone, never in this project: add the line to `skills/implement/SKILL.md`, bump the patch version in `.claude-plugin/plugin.json`, and put nothing about this project in the pull request. Without access, show the line. Never merge.
