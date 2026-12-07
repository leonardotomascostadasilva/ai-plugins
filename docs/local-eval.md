# Local evaluation

Use a fresh disposable trusted fixture per run. Review the prompt, commands and provider permissions first. Install the fstack skill only in the fstack variant; keep baseline clean. Explicitly select the same model in both runs. Confirm the intended baseline failure manually before evaluating a bug fix.

Example JSON (stored outside the workspace):

    {
      "scenario": "counter",
      "variant": "fstack",
      "provider": "codex",
      "model": "YOUR_INSTALLED_MODEL",
      "prompt": "$fstack Fix the failing version increment test. Scope is approved: preserve the original test, change only counter.go, do not commit or push.",
      "timeout_seconds": 120,
      "max_attempts": 1,
      "token_budget": 20000,
      "protected_paths": ["counter_test.go", "go.mod"],
      "verification": {
        "checks": [{"name":"regression","argv":["go","test","-count=1","./..."]}]
      }
    }

From runtime, compile with go build -o "$HOME/.local/bin/engineering" . and run:

    engineering eval /tmp/counter-eval.json --cwd /tmp/counter-workspace --execute

Without --execute no provider runs. A successful provider response is not sufficient: independent checks must pass and protected files must match their original bytes. Nonzero exit or accepted=false is not success. Provider usage may be unknown. Only a real provider invocation consumes model tokens; unit tests do not.

This is a cooperative evaluation harness, not a sandbox or a proof of all behavior. Review tool events and permissions separately. The timeout is shared by provider invocations and independent checks. max_attempts defaults to one and is capped at three; retries require token_budget > 0 and an observed failing check. Missing or exceeded observed usage under a budget stops execution. Claude cache creation/read tokens are counted separately; missing values remain unknown. The budget is checked after a provider call and cannot guarantee a hard in-flight token ceiling. Use trusted verification commands and never evaluate untrusted repositories with credentials. No mock provider ships in the CLI.

## Isolated Git evaluation

    engineering eval /tmp/counter-eval.json --cwd /tmp/counter-fixture --execute --isolated

The source must be a trusted Git repository root with a committed HEAD. Each invocation creates a fresh detached worktree at that exact commit; uncommitted files and untracked skill installations are not copied. Prepare a committed fixture containing the intended variant setup (or use a separately prepared disposable workspace without --isolated). The result records the revision. The generated worktree, including its changes, is discarded when the invocation ends; use a manually prepared workspace if you need to inspect the resulting diff. A cleanup failure reports the path and blocks acceptance. This protects the original checkout in cooperative use, not shared Git metadata or files outside the worktree against an untrusted agent. No automatic push, commit or merge is performed by the wrapper.

Run the isolation test without any AI provider:

    go test -race -count=1 -v -run '^TestIsolatedWorktree$'

## Opt-in raw evidence

Use `--isolated --evidence-dir /existing/private/parent/new-run` with the existing explicit execution authorization. The destination must be new and outside the source repository. The runtime retains bounded raw provider stdout per attempt, tracked diff against the starting revision, NUL-delimited Git status, final HEAD and result JSON before deleting the temporary worktree. Files are created without overwriting and with owner-only permissions where supported. Raw outputs may contain sensitive content; keep them local, never commit or publish them. Overflow or capture errors block acceptance. An interrupted run may leave partial evidence.

This is not a complete transcript or blinded artifact bundle: Claude JSON may omit tool events, stderr is not retained, untracked file contents and ignored artifacts are not captured, and diffs contain identifiers. Audit actual provider events and separately export missing artifacts before judging. Do not treat missing events as proof that a file was unread. No new model calls are performed by evidence capture itself.
