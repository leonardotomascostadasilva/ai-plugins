This skill takes the current conversation context and codebase understanding and produces a spec. Do NOT interview the user; just synthesize what you already know.

Read the issue tracker in `docs/agents/issue-tracker.md` and the triage label vocabulary in `docs/agents/triage-labels.md`, when they exist. If it is missing, ask the user where issues live: GitHub Issues (with `gh`) or local files under `.scratch/`.

## Process

1. Explore the repo to understand the current state of the codebase, if you haven't already. Use the project's domain glossary vocabulary throughout the spec, and respect any ADRs in the area you're touching.

2. Sketch out the seams at which you're going to test the feature. Existing seams should be preferred to new ones. Use the highest seam possible. If new seams are needed, propose them at the highest point you can. The fewer seams across the codebase, the better - the ideal number is one.

Check with the user that these seams match their expectations.

3. Write the spec from [templates/spec.md](../../templates/spec.md), filled as [templates/README.md](../../templates/README.md) says, then publish it to the project issue tracker. Apply the `ready-for-agent` triage label - no need for additional triage.
