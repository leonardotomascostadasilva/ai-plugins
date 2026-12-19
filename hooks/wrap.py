#!/usr/bin/env python3
"""PreToolUse hook for Bash: sends a single build or test command (pytest,
npm test, go test, dotnet test, cargo test, make, ...) through run.py, so only
its digest enters the context and the full output waits in a log.

Anything else runs unchanged: pipes, redirects, command lists, subshells,
background runs, and watch or debugger runs whose output must stay live.
MAESTRO_WRAP=0 in the session's environment turns it off. On any doubt it
prints nothing, which leaves the call as it is.
"""

import json
import os
import re
import shlex
import sys
from pathlib import Path

RUNNER = re.compile(
    r"^(go (test|build|vet)|pytest|python3? -m pytest|npm (test|t|run (test|build))|yarn (test|build)"
    r"|pnpm (test|build)|npx (jest|vitest|tsc)|jest|vitest|tsc|dotnet (test|build)"
    r"|cargo (test|build|check|clippy)|mvn|\./mvnw|gradle|\./gradlew|make|ctest|rspec"
    r"|bundle exec rspec|mix test|phpunit|vendor/bin/phpunit)( |$)")
LIVE = re.compile(r"(^| )(--watch|--watchAll|--pdb|--interactive)( |=|$)")
SHELL = re.compile(r"[|&;<>`()\n\r\\]")


def run_py():
    root = os.environ.get("CLAUDE_PLUGIN_ROOT") or str(Path(__file__).resolve().parents[1])
    return str(Path(root) / "skills" / "verify" / "scripts" / "run.py")


def wrapped(payload):
    """The updatedInput for this call, or None to leave it alone."""
    if payload.get("tool_name") != "Bash":
        return None
    tool_input = payload.get("tool_input")
    if not isinstance(tool_input, dict) or tool_input.get("run_in_background"):
        return None
    command = tool_input.get("command")
    if not isinstance(command, str):
        return None
    command = command.strip()
    if SHELL.search(command) or not RUNNER.match(command) or LIVE.search(command):
        return None
    return {**tool_input, "command": f"python3 {shlex.quote(run_py())} {command}"}


def main():
    if os.environ.get("MAESTRO_WRAP") == "0":
        return
    try:
        payload = json.load(sys.stdin)
    except ValueError:
        return
    if not isinstance(payload, dict):
        return
    updated = wrapped(payload)
    if updated is not None:
        json.dump({"hookSpecificOutput": {"hookEventName": "PreToolUse", "updatedInput": updated}}, sys.stdout)
        print()


if __name__ == "__main__":
    main()
