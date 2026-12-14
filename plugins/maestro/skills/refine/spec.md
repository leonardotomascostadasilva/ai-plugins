# To spec

Turn the current conversation and your understanding of the code into a specification. Do not interview; synthesize what is already known.

1. Explore the code if you have not. Use the glossary vocabulary and respect ADRs in the area.
2. Sketch the test seams. Prefer existing seams and the highest one possible; the fewer seams, the better, ideally one. Confirm the seams with the user.
3. Write the specification with the template below and publish it to the tracker in `docs/agents/issue-tracker.md`, or `.scratch/<feature-slug>/spec.md` without one.

```markdown
## Problem

<the problem from the user's perspective>

## Solution

<the solution from the user's perspective>

## User stories

1. As a <actor>, I want <feature>, so that <benefit>

## Acceptance criteria

- [ ] <observable criterion>

## Implementation decisions

<modules built or changed and their interfaces, architectural decisions, schema changes, API contracts, specific interactions>

## Testing decisions

<agreed seams, modules under test, prior art for similar tests in the codebase>

## Out of scope

<what this specification deliberately leaves out>

## Further notes

<anything else>
```

Make the user stories extensive, covering every aspect of the feature. Avoid file paths and code snippets; they go stale. Keep a snippet only when a prototype encoded a decision more precisely than prose, such as a schema or state machine, and say it came from a prototype.
