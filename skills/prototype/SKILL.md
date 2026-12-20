---
name: prototype
model: opus
user-invocable: false
description: Build a throwaway C# console app that answers one backend design question, such as whether a state model, a data shape or an API feels right. Use when a decision needs code run before it is made.
---

# Prototype

A prototype is **throwaway code that answers one question**. Write the question at the top of `Program.cs` as a comment; the prototype is done when it has an answer.

1. **A console app on a throwaway branch**: `prototype/<question-slug>`, never the feature branch. Create it with `dotnet new console -o prototypes/<question-slug>` and reference the real projects only when the question is about them.
2. **One command to run**: `dotnet run --project prototypes/<question-slug>`.
3. **Drive the real cases.** Write the scenarios that matter, the awkward ones first, as plain calls in `Program.cs`. After each step, print the whole relevant state, so the user sees what changed.
4. **In memory.** No database, files or network unless the question is about them; then use a scratch one named `prototype-wipe-me`.
5. **No polish.** No tests, no error handling beyond what lets it run, no abstractions, no NuGet package the question does not need.
6. **Capture the answer.** Commit the prototype to its branch. Write the verdict and the question it settled where the work is tracked: the ticket, or the wayfinder map. Only the decision reaches the feature branch, as a spec line or a ticket; the prototype code does not.
