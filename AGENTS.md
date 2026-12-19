# Maestro

Keep the workflow in shared skills and native harness features. Keep Go limited to local observability and context efficiency. Put project-specific rules in the consumer repository.

Before delivery, run the development checks in README.md. Verify behavior against the approved acceptance criteria and obtain independent review of the final diff. Keep irreversible actions subject to explicit approval.

## Verify

`/verify` for this repository runs these from the root and reports each as pass, fail or not run:

1. Go: `test -z "$(gofmt -l .)"`, `go vet ./...`, `go test -race -count=1 ./...`, `go build ./cmd/maestro` (lifecycle hooks, `status` token columns, `run` digest, `check` verdicts and approvals).
2. Skills and plugin layout: `python3 -B -m unittest discover -s tests`. `PluginTest` checks the skill set, each `SKILL.md` at most 1100 characters and 130 words, flow's links, both provider manifests and hooks, and the read-only Sonnet reviewer at most 90 words; `TokenAuditTest` checks that `audit.sh` is deterministic and read-only.
3. Token budget: `bash scripts/token-bench.sh` measures raw versus `maestro run` output on a throwaway project with a known failing suite (needs pytest). Report the table; a drop in `saved` is a regression.
4. Mutation, when Go code changed and `gremlins` is installed: `gremlins unleash --diff origin/main --threshold-efficacy 95 -S lt ./cmd/maestro`. Report the surviving mutants; pin each one a test can observe. The threshold is above setup's suggested 90 because this package measured 96% with only equivalent mutants left.
5. When skills changed, diff the instruction bytes against the base (`git diff --stat`), and confirm that no rule or link was lost.
