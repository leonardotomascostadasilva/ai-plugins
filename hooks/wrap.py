#!/usr/bin/env python3
"""PreToolUse hook for Bash: sends a single build or test command (pytest,
npm test, go test, dotnet test, cargo test, make, ...) through run.py, so only
its digest enters the context and the full output waits in a log.

Permission rules see the rewritten command, so the hook mirrors the user's own
rules for the original one: it wraps a command only when an allow rule in the
settings files already permits it (or the session bypasses permissions) and no
deny rule matches it, and then answers "allow" for the wrapped form. Anything
else runs unchanged through the normal permission flow, so the hook never
grants what the user has not granted and never adds a prompt. Rules given on
the command line (--allowedTools) are not visible to a hook: those commands
run unwrapped.

Also left alone: pipes, redirects, command lists, subshells, background runs,
and watch or debugger runs whose output must stay live. MAESTRO_WRAP=0 turns
the hook off. On any doubt it prints nothing, which leaves the call as it is.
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
MANAGED = [Path("/etc/claude-code/managed-settings.json"),
           Path("/Library/Application Support/ClaudeCode/managed-settings.json")]


def run_py():
    root = os.environ.get("CLAUDE_PLUGIN_ROOT") or str(Path(__file__).resolve().parents[1])
    return str(Path(root) / "skills" / "verify" / "scripts" / "run.py")


def settings_files(cwd):
    project = Path(os.environ.get("CLAUDE_PROJECT_DIR") or cwd or ".")
    config = Path(os.environ.get("CLAUDE_CONFIG_DIR") or Path.home() / ".claude")
    return [config / "settings.json", project / ".claude" / "settings.json",
            project / ".claude" / "settings.local.json", *MANAGED]


def rules(cwd):
    """The Bash allow and deny rules of every settings file, as their inner patterns."""
    found = {"allow": [], "deny": []}
    for path in settings_files(cwd):
        try:
            permissions = json.loads(path.read_text()).get("permissions") or {}
        except (OSError, ValueError, AttributeError):
            continue
        for kind in found:
            for rule in permissions.get(kind) or []:
                if not isinstance(rule, str):
                    continue
                rule = rule.strip()
                if rule == "Bash":
                    found[kind].append("*")
                elif rule.startswith("Bash(") and rule.endswith(")"):
                    found[kind].append(rule[5:-1].strip())
    return found


def matches(pattern, command, loose):
    """Whether a Bash rule's pattern covers the command. A loose match (for deny
    rules) errs toward matching; a strict one (for allow rules) toward not."""
    if pattern in ("*", ""):
        return True
    if pattern.endswith(":*"):
        prefix = pattern[:-2].strip()
        if loose:
            return command.startswith(prefix)
        return command == prefix or command.startswith(prefix + " ")
    if "*" in pattern:
        regex = ".*".join(re.escape(part) for part in pattern.split("*"))
        return re.fullmatch(regex, command, re.S) is not None
    return command == pattern


def permitted(command, payload):
    found = rules(payload.get("cwd"))
    if any(matches(p, command, loose=True) for p in found["deny"]):
        return False
    if payload.get("permission_mode") == "bypassPermissions":
        return True
    return any(matches(p, command, loose=False) for p in found["allow"])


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
    if not permitted(command, payload):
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
    if updated is None:
        return
    json.dump({"hookSpecificOutput": {
        "hookEventName": "PreToolUse",
        "permissionDecision": "allow",
        "permissionDecisionReason": "Maestro: the original command is allowed by your settings; its output goes through run.py",
        "updatedInput": updated,
    }}, sys.stdout)
    print()


if __name__ == "__main__":
    main()
