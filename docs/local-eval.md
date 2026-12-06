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
      "protected_paths": ["counter_test.go", "go.mod"],
      "verification": {
        "checks": [{"name":"regression","argv":["go","test","-count=1","./..."]}]
      }
    }

From runtime, compile with go build -o "$HOME/.local/bin/engineering" . and run:

    engineering eval /tmp/counter-eval.json --cwd /tmp/counter-workspace --execute

Without --execute no provider runs. A successful provider response is not sufficient: independent checks must pass and protected files must match their original bytes. Nonzero exit or accepted=false is not success. Provider usage may be unknown. Only a real provider invocation consumes model tokens; unit tests do not.

This is a cooperative evaluation harness, not a sandbox or a proof of all behavior. Review tool events and permissions separately. The timeout applies per subprocess, not the entire evaluation. Use trusted verification commands and never evaluate untrusted repositories with credentials. No mock provider ships in the CLI.
