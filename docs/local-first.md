# Local scheduler CLI

From an ai-plugins clone, set RUNNER to the absolute path of plugins/engineering/scripts/local_run.py. Use Python 3.11+.

```sh
python3 "$RUNNER" . counter init --file /tmp/spec.md
# Only after actual human confirmation:
python3 "$RUNNER" . counter approve --confirm
python3 "$RUNNER" . counter plan --file /tmp/plan.json
python3 "$RUNNER" . counter claim
python3 "$RUNNER" . counter pass --task fix --attempt 0 --evidence "test output reference"
python3 "$RUNNER" . counter candidate --candidate diff-id
python3 "$RUNNER" . counter review --candidate diff-id --evidence "independent review reference"
python3 "$RUNNER" . counter verification --candidate diff-id --evidence "independent test reference"
python3 "$RUNNER" . counter status
```

Example plan: [{"id":"fix","scope":"Correct increment","criteria":["Original test passes"]}]. The main session uses native agent tools to do actual work between commands. Do not manually record a pass without evidence. Candidate IDs must identify actual current changes. If review or verification fails, use `repair --task fix --candidate diff-id --evidence 'failure reference'` to reopen the affected slice and dependent tasks, clear candidate evidence and consume a bounded repair attempt. Stop on blocked state. Use fail/recover with the current task and attempt and evidence; recovery consumes one repair attempt. A changed spec invalidates approval. No process isolation or authenticated approval enforcement is claimed.
