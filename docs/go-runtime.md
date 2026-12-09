# Go runtime

The single Go runtime provides the local scheduler, component validation, Codex installation and explicit command verification. Build from runtime with go test ./... and go build -o engineering . (engineering.exe on Windows). See [distribution](distribution.md) and [scheduler CLI](local-first.md).

Scheduler records live in `.engineering/runs/`. Use the scheduler transitions and explicit verification to record changes, checks and review evidence. The runtime reads existing state after semantic validation.

Supported targets: macOS and Windows, amd64 and arm64. Approval and locks are cooperative, not a security boundary.
