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
the command line (--allowedTools, --disallowedTools) are read from the
arguments of the claude process that runs the hook.

Also left alone: pipes, redirects, command lists, subshells, background runs,
and watch or debugger runs whose output must stay live. MAESTRO_WRAP=0 turns
the hook off. On any doubt it prints nothing, which leaves the call as it is.
"""

import json
import os
import re
import shlex
import subprocess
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


def process_args(pid):
    """The command line and parent of a process, or (None, None)."""
    proc = Path(f"/proc/{pid}")
    if proc.exists():
        try:
            args = proc.joinpath("cmdline").read_bytes().split(b"\0")
            ppid = int(proc.joinpath("stat").read_text().rsplit(")", 1)[1].split()[1])
            return [a.decode(errors="replace") for a in args if a], ppid
        except (OSError, ValueError, IndexError):
            return None, None
    try:
        out = subprocess.run(["ps", "-o", "ppid=", "-o", "command=", "-p", str(pid)],
                             capture_output=True, text=True, timeout=2).stdout.strip()
        ppid, _, command = out.partition(" ")
        return shlex.split(command), int(ppid)
    except (OSError, ValueError, subprocess.SubprocessError):
        return None, None


def split_rules(value):
    """Splits a --allowedTools value on commas and blanks outside parentheses."""
    out, depth, word = [], 0, ""
    for c in value:
        depth += (c == "(") - (c == ")")
        if depth == 0 and (c == "," or c.isspace()):
            if word:
                out.append(word)
            word = ""
        else:
            word += c
    return out + ([word] if word else [])


def command_line_rules():
    """allow and deny rules from the arguments of the claude process above this hook."""
    found = {"allow": [], "deny": []}
    flags = {"--allowedTools": "allow", "--allowed-tools": "allow",
             "--disallowedTools": "deny", "--disallowed-tools": "deny"}
    pid = os.getppid()
    for _ in range(6):
        args, parent = process_args(pid)
        if not args:
            break
        if any(Path(a).name == "claude" or a.endswith("/cli.js") for a in args[:2]):
            kind = None
            for arg in args[1:]:
                name, eq, value = arg.partition("=")
                if name in flags:
                    kind = flags[name]
                    if eq:
                        found[kind] += split_rules(value)
                elif arg.startswith("-"):
                    kind = None
                elif kind:
                    found[kind] += split_rules(arg)
            break
        if not parent or parent <= 1:
            break
        pid = parent
    return found


def rules(cwd):
    """The Bash allow and deny rules of every settings file and the command
    line, as their inner patterns."""
    found = {"allow": [], "deny": []}
    sources = [command_line_rules()]
    for path in settings_files(cwd):
        try:
            sources.append(json.loads(path.read_text()).get("permissions") or {})
        except (OSError, ValueError, AttributeError):
            continue
    for permissions in sources:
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
