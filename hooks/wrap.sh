#!/bin/sh
# PreToolUse hook for Bash: sends a single build or test command (pytest,
# npm test, go test, dotnet test, cargo test, make, ...) through run.sh, so
# only its digest enters the context and the full output waits in a log.
# Anything else runs unchanged: pipes, redirects, command lists, subshells,
# background runs, and watch or debugger runs whose output must stay live.
# MAESTRO_WRAP=0 in the session's environment turns it off.
[ "${MAESTRO_WRAP:-1}" = 0 ] && exit 0
here=$(cd "$(dirname "$0")" && pwd)
MAESTRO_RUN_SH=${CLAUDE_PLUGIN_ROOT:-$here/..}/skills/verify/scripts/run.sh
export MAESTRO_RUN_SH
exec awk -f "$here/wrap.awk"
