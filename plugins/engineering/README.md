# Engineering plugin

A collection of pragmatic software engineering agents and skills.

## Explorer

A language-independent, read-only agent for technical discovery. It uses Read, Grep, and Glob to trace code and returns concise findings with source references. It inherits the parent model.

## Try locally

From the marketplace repository:

```sh
claude --plugin-dir ./plugins/engineering
```

Ask Claude to use the explorer agent to trace a subsystem in the target repository. For a different working directory, pass the absolute plugin directory instead.

## Validation

Check that the agent is discoverable, can trace a representative code path with accurate file references, reports unknowns, and does not modify files. Compare token usage and accuracy with a baseline session before claiming efficiency gains.

The initial release contains only the explorer agent; workflow skills and other provider integrations are intentionally deferred.
