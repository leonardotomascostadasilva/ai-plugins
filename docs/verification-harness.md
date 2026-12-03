# Local verification harness

Use existing CI commands first. Define reviewed checks in JSON, e.g. {"checks":[{"name":"unit","argv":["dotnet","test","--no-restore"]}]}. Run from a trusted isolated workspace:

    engineering verify checks.json --cwd /path/to/project --execute

Without --execute the runtime refuses execution. Exit 0 means all checks passed; nonzero indicates failure or blockage. Results include PASS, FAIL or BLOCKED and output evidence where available. This does not prove coverage or acceptance criteria. No implicit shell is used, but arbitrary executables can have side effects. Review commands and environment first. Timeout applies per command, not an entire process tree. Output may contain sensitive data; keep reports local.

Self-tests: from runtime, go test ./... .
