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

Example plan: [{"id":"fix","scope":"Correct increment","criteria":["Original test passes"]}]. The main session uses native agent tools to do actual work between commands. Do not manually record a pass without evidence. Candidate IDs must identify actual current changes. If review or verification fails, use `repair --task fix --candidate diff-id --evidence 'failure reference'` to reopen the affected slice and dependent tasks, clear candidate evidence and consume a bounded repair attempt. Stop on blocked state. Use fail/recover with the current task and attempt and evidence; recovery consumes one repair attempt. A changed spec invalidates approval. No process isolation or authenticated approval enforcement is claimed.
