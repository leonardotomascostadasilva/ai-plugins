# Go runtime

The single Go runtime provides the local scheduler, component validation, Codex installation and explicit command verification. Build from runtime with go test ./... and go build -o engineering . (engineering.exe on Windows). See [distribution](distribution.md) and [scheduler CLI](local-first.md).

The Python implementations and their independent record schemas are retired. Existing scheduler state.json files remain readable subject to semantic validation. Standalone historical record validation and automatic argv retry are no longer supported; use scheduler transitions and explicit verification instead. No server, API client or automatic download is introduced.

Supported targets: macOS and Windows, amd64 and arm64. Approval and locks are cooperative, not a security boundary.
