# Local verification harness

Python 3.10+. Use existing CI commands first. Optional runner: define reviewed local checks in JSON, e.g. {"checks":[{"name":"unit","argv":["dotnet","test","--no-restore"]}]}. Run from a trusted isolated workspace:

    python scripts/verify.py checks.json --cwd /path/to/project
    python scripts/verify.py checks.json --cwd /path/to/project --execute

Without --execute it only displays the configuration and exits 2. With it, exit 0 means all configured commands exited successfully; exit 1 means a check failed or was blocked. This does not prove coverage or acceptance criteria. No shell expansion is performed, but arbitrary executables and test code can still have side effects. Review commands and environment first. Output may contain sensitive data; keep reports local. Timeout applies per command, not an entire process tree.

Run self-tests: python -m unittest discover -s scripts -p "test_*.py".
