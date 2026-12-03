# Go runtime migration

The standard-library Go executable preserves the local scheduler CLI and JSON state format. Existing runs can be resumed without migration. No HTTP, API client or background process is introduced.

Build for development: from runtime, run go test ./... and go build -o engineering . (use engineering.exe on Windows). Invoke engineering PROJECT RUN ACTION with the same arguments as local_run.py.

This first migration PR adds and tests the Go implementation alongside Python. Existing provider entrypoints and installers remain unchanged until binary distribution is verified. Python is still required for the existing released plugin. The next integration step is packaging signed or checksum-verified platform binaries and replacing the provider entrypoints and Codex installer. Do not download binaries at runtime without explicit authorization.

Supported deployment targets: macOS arm64/amd64 and Windows arm64/amd64. Go is required only for building, not executing the compiled runtime. Approval and worker locking remain cooperative, not a provider security boundary. Windows uses MoveFileExW replacement; macOS uses rename.
