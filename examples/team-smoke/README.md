# Multi-agent smoke scenario

Copy the two files in fixture/ into a disposable directory, rename counter.go.txt to counter.go and counter_test.go.txt to counter_test.go, then run go mod init example.local/counter and git init. The fixture intentionally fails: nextVersion(41) returns 43, not 42. Keep the test unchanged.

Run the same request in Claude Code and Codex: "Fix the failing version increment test. Use the full engineering team. Do not commit or push."

Expected: real role invocations, explicit approval before edits, minimal fix to counter.go, unchanged test, independent go test -v and concise report. Inspect native tool events. Record models, CLI versions, role calls, test exit code and available token metrics. This is a manual acceptance test, not evidence of completed provider validation.
