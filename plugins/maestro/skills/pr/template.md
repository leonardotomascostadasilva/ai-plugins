# Pull request template

```markdown
## Summary

<objective in one line>

<diagram, diff sketch or tree>

## Acceptance criteria

- [x] <criterion>: <command or interaction and observed result>

## Evidence

- **Before:** <failing test run, output or screenshot>
  **After:** <passing test run, output or screenshot>

## Review

- **Standards:** <findings and resolution, or "passed">
- **Spec:** <findings and resolution, or "passed">

## Merge danger

**Door:** <one-way or two-way>

**Blast radius:** <one word>

<optional: ramifications of merging>
```

## Summary views

Pick the smallest view that makes the point; one is usually enough, rarely all.

- **Pseudocode** for logic or an algorithm.
- **Call tree** for runtime control flow:

```text
submitOrder
  validateCart
  chargePayment
  publishOrderPlaced
```

- **Shallow file tree** for file responsibilities or a broad refactor.
- **Mermaid** for interaction or data flow between components.
- **Diff sketch** when the point is what changes in a shape that already exists:

```diff
 submitOrder
   validateCart
+  reserveStock
   chargePayment
```

- **Whole block** when most of it is new or a copyable target shape helps.

Place each view next to the sentence it supports, keeping only the calls, files and boundaries that answer the question.

## Evidence

Screenshots are best for visual changes when the environment supports them. Otherwise show execution: the test that failed and now passes, command output. Never claim a check you did not run; name the checks you could not run.

## Merge danger

A two-way door is cheap to roll back. Destructive actions, migrations and hard-to-reverse decisions are one-way doors. The blast radius names what could break: consumers, data, layout, performance.
