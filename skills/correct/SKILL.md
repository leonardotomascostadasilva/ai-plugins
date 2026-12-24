---
name: correct
description: Find the mistakes agents keep repeating in a C# repository and make each one impossible, with structure, types, build errors or tests before written rules.
disable-model-invocation: true
---

The user keeps correcting the same mistakes in this repository. Change it so the next agent cannot make them. Assume that agent sees only the files it opened, copies the nearest example and takes the shortest path that compiles. Talk in the user's language, without narrating the work.

## 1. Find

If the user names a mistake, work only on that one. Otherwise read the recent commits, reverts, review comments, `CLAUDE.md` and comments that explain workarounds, and group the mistakes into classes. A class counts once it has happened twice.

## 2. Choose the earliest level that works

1. **Structure:** one owner for each piece of state and one way to do each task. Use `internal` and project references so the wrong call does not compile. Delete the old way an agent would copy.
2. **Types:** nullable enabled, `required`, records, a type of its own instead of a loose `string` or `decimal`.
3. **Roslyn as the lint**, an error that breaks the build, when the wrong code would still compile:
   - a forbidden API: `Microsoft.CodeAnalysis.BannedApiAnalyzers`, with a message in `BannedSymbols.txt` that names what to use instead;
   - an existing rule: `dotnet_diagnostic.<id>.severity = error` in `.editorconfig`, with `EnforceCodeStyleInBuild` for the `IDE` rules;
   - a custom Roslyn analyzer only when nothing ready covers it, with an error message that names the fix.
4. **Test:**
   - of the architecture, for who may depend on whom, naming and where a class lives: the library the project uses or, with none, ArchUnitNET. All of these go in one `ArchitectureTests.cs`, one test per rule;
   - of the behaviour, for a business rule, in the class's own test file.
5. **Rule in `CLAUDE.md`:** last, only for judgment calls. Nothing fails when an agent skips it.

## 3. Agree

Show each class with its evidence, the level chosen, why an earlier one does not work, and any new package. Ask with `AskUserQuestion` which ones to apply. Change nothing before the answer.

## 4. Fix and prove

For each accepted class, fix the code that breaks the rule, add the protection, then put the past mistake back, see the build or test fail because of it, and remove it. If there are too many old cases to fix now, suppress only those, so that new ones fail. An exception uses `[SuppressMessage]` with a `Justification`, and only the user approves it.

Keep one table in `CLAUDE.md`, `Rule | Enforced by`, and drop a rule once its mistake cannot happen.

Do not commit. End with one line per class: what now stops it, and the proof.
