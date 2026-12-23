---
name: implement
description: Implement a change test-first, in simple C#, and stop before the commit for the user to review. Use after refine or on a direct request to implement, in English or Portuguese ("implement", "implementar", "pode implementar", "implementa o .scratch/refine-...").
---

Implement what was decided in this conversation or in the `.scratch/refine-<slug>.md` the user names; with neither, the request itself. Change nothing else. Do not narrate the work. Talk in the user's language.

Decisions made in refine win over the rules below. Ask with `AskUserQuestion`, then go on, when:

- the project's style conflicts with these rules and nobody decided which one holds;
- a decision turns out to be missing or not to work.

## Loop

One behaviour at a time: write the test, run it and see it fail for the right reason, write the least code that passes, run it again. Run the whole suite once at the end.

## Code

- Controller calls service; service calls repository or HTTP gateway. Nothing in between.
- Plain `if`s and rules, read top to bottom in the service method.
- No private method with a single caller, however long the method gets: keep it inline.
- A design pattern only when it leaves the code simpler. Say why at the end.
- No comments.

## Tests

- Unit tests for controller, service and gateway. For a repository, only when it has logic of its own (mapping, a filter built in code, nulls).
- Every `[Fact]` and `[Theory]` builds its whole arrange. Share nothing: no fields, constructor setup, fixtures, builders or helpers.
- Split every test with `//Arrange`, `//Act` and `//Assert`. No other comments.
- Mock with the library the project uses; with none, NSubstitute.
- Add a CsCheck property test when a rule has an invariant (a discount never makes the total negative). Ask before adding the package.

## End

Do not commit. Finish in a few lines: what works now, the suite's result, any repository left without tests, and anything open.
