---
name: fstack
description: Route engineering work through focused playbooks and verified delivery.
disable-model-invocation: true
argument-hint: "[goal]"
---

Factory Stack: from idea to verified pull request.

Read only the matching playbook in playbooks/ and principles.md. State the selected playbook and its completion criteria. Route by intent, then adapt depth to risk; do not automatically spawn a fixed team.

- Read-only questions: investigate.
- New behavior: feature.
- Defect: bugfix.
- Behavior-preserving restructuring: refactor.
- Measured optimization: performance.
- Approved backlog: autopilot.
- Existing PR or CI failure: babysit.
- Interrupted run: resume.

For implementation use the existing engineering-mode skill as the execution adapter, preserving approval, persisted state, bounded repairs, independent verification and permissions. Read handoff.md before delegation or authorized delivery. Pass the selected playbook and existing context references; avoid repeating discovery or approval for unchanged scope. The adapter remains session-bound in this release. Never claim autonomous process recovery or automatic PR delivery unless observed. Do not merge automatically.
