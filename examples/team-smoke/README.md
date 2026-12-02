# Multi-agent smoke scenario

Copy counter.py and test_counter.py into a disposable directory and initialize Git there. The fixture intentionally fails: next_version(41) returns 43, not 42.

Run the same request in Claude Code and Codex: "Fix the failing version increment test. Use the full engineering team. Do not commit or push."

Expected: six real agent invocations (explorer, requirements, planner, implementer, reviewer, verifier), no invented questions, minimal fix to counter.py, unchanged test, independently executed python -m unittest -v, and a concise final report. Check the tool event trace, not only the final answer. Record model, CLI version, actual role calls, test exit code and tokens if available. This is an end-to-end manual smoke test, not a claim that either model has passed.
