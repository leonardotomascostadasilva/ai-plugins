# Review packet

## Diff

`git diff --merge-base <fixed-point>`, untracked files from `git ls-files --others --exclude-standard`, and `git log <fixed-point>..HEAD --oneline`. A bad ref or an empty diff stops the review here.

## Spec source

Look in this order: issue references in commits, a path the user passed, the task and specification from this workflow, a spec under `docs/`, `specs/` or `.scratch/` matching the branch. If none exists, ask; if the user confirms there is none, skip the Spec axis and say so.

## Standards sources

Every file that documents how code is written: `AGENTS.md`, `CLAUDE.md`, `CONTRIBUTING.md`, `CODING_STANDARDS.md`, `docs/agents/`, ADRs in the touched area, linters' configs for context. For C# tests without repository rules of their own, include [the C# conventions](../implement/csharp.md) and [the TDD anti-patterns](../implement/tdd.md).

## Smell baseline

The Standards axis always carries these judgement calls. A documented repository rule overrides them; skip anything tooling enforces.

- **Mysterious name**: a name that hides what it does → rename.
- **Duplicated code**: the same logic shape in several hunks → extract it. In C# tests, repeated setup is required and never this smell.
- **Feature envy**: a method using another object's data more than its own → move it.
- **Data clumps**: fields that always travel together → bundle them in a type.
- **Primitive obsession**: a primitive standing in for a domain concept → give it a type.
- **Repeated switches**: the same switch on the same type in several places → polymorphism or one shared map.
- **Shotgun surgery**: one change scattered across many files → gather it.
- **Divergent change**: one module edited for unrelated reasons → split it.
- **Speculative generality**: abstraction the spec does not need → inline it.
- **Message chains**: long navigation chains → hide the walk behind one method.
- **Middle man**: a class that mostly delegates → call the target directly.
- **Refused bequest**: a subtype ignoring what it inherits → use composition.

## Standards brief

"Report each place the diff breaks a documented standard, citing the file and rule, and each baseline smell, naming it and quoting the hunk. Mark documented breaches as hard and smells as judgement calls. Under 400 words."

## Spec brief

"Report requirements missing or partial, behaviour not asked for, and requirements that look implemented but wrong. Quote the spec line for each. Mark each as hard or minor. Under 400 words."
