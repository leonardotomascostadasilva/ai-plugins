# Local scheduler CLI

Use the trusted installed engineering executable on PATH (engineering.exe on Windows).

```sh
engineering run . counter init --file /tmp/spec.md
# Only after actual human confirmation:
engineering run . counter approve --confirm
engineering run . counter plan --file /tmp/plan.json
engineering run . counter claim
engineering run . counter pass --task fix --attempt 0 --evidence "test output reference"
engineering run . counter candidate --candidate diff-id
engineering run . counter review --candidate diff-id --evidence "independent review reference"
engineering run . counter verification --candidate diff-id --evidence "independent test reference"
engineering run . counter status
```

Example plan: [{"id":"fix","scope":"Correct increment","criteria":["Original test passes"]}]. The main session uses native agent tools to do actual work between commands. Do not manually record a pass without evidence. The runtime fingerprints project files, including new and ignored files, excluding root .git and .engineering. Review, verification and readiness require a matching fingerprint. Existing candidates without fingerprints must be registered again and reviewed again. Generated files can invalidate the snapshot; keep test outputs outside the project or finish generating them before registering the candidate. Symlinks are hashed by link target text, not external content. This is a cooperative snapshot, not protection against concurrent edits. If review or verification fails, use `repair --task fix --candidate diff-id --evidence 'failure reference'` to reopen the affected slice and dependent tasks, clear candidate evidence and consume a bounded repair attempt. Stop on blocked state. Use fail/recover with the current task and attempt and evidence; recovery consumes one repair attempt. A changed spec invalidates approval. No process isolation or authenticated approval enforcement is claimed.
