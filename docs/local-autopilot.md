# Approved local autopilot

This is a sequential executor for a trusted, prepared workspace. It reuses the existing approved plan and state machine; it does not replace independent final review or the delivery gate. No mock provider is included in the executable.

Prepare an execution config outside the project, for example /tmp/autopilot.json:

    {
      "provider": "codex",
      "model": "YOUR_INSTALLED_MODEL",
      "timeout_seconds": 300,
      "token_budget": 20000,
      "plan": [
        {"id":"fix","scope":"Fix counter.go only","criteria":["Original regression passes"]}
      ],
      "task_checks": {
        "fix":{"checks":[{"name":"regression","argv":["go","test","-count=1","./..."]}]}
      },
      "protected_paths": ["counter_test.go", "go.mod"]
    }

On macOS, compute the approved execution configuration digest and extract the plan:

    shasum -a 256 /tmp/autopilot.json
    jq '.plan' /tmp/autopilot.json > /tmp/autopilot-plan.json

Put the exact digest in the reviewed specification as Autopilot-SHA256: HASH. Review the scope, provider/model, budget and commands before approving the specification. Existing final gate rules still require their own Checks-SHA256 and approved configuration.

    engineering run PROJECT counter init --file /tmp/spec.md
    engineering run PROJECT counter approve --confirm
    engineering run PROJECT counter plan --file /tmp/autopilot-plan.json
    engineering autopilot PROJECT counter /tmp/autopilot.json --execute
    engineering run PROJECT counter status

The --execute command invokes the real provider and consumes model usage. To validate without any model calls, run:

    go test -race -count=1 -v -run '^TestAutopilot'

The scheduler claims one task at a time, reuses the dependency state and compact context, runs task-specific checks, records observed usage and evidence under .engineering/runs/counter, and retries only failed independent checks within the existing repair bound. A rerun uses the same approved configuration and persistent usage journal. Do not edit the journal or reset its budget to resume. Unknown usage, a stale lock, an unfinished attempt or an unavailable provider blocks execution; inspect the worker and evidence before explicit recovery. If usage is uncertain, use a new reviewed run with a conservatively chosen budget. A provider invocation can exceed the observed token budget before reporting usage.

This is cooperative automation, not an OS sandbox or a guarantee against hostile agents. The workspace is shared sequentially by tasks; use a dedicated trusted checkout. The scheduler does not start parallel writers, create a candidate, run independent final review, commit, push, publish a PR or merge. Follow the existing candidate/review/gate/delivery flow after task completion. Task-specific checks may be insufficient for overall acceptance; run the full final approved gate. Live Codex and Claude acceptance remains outstanding.
