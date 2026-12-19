#!/bin/sh
# Runs a build or test command, keeps its full output in a log and prints a
# short digest: on success the summary lines, on failure the problem lines with
# five lines of context, the summary and the last 15 lines. Exits with the
# command's code. Usage: sh run.sh <command> [args...]
# Logs go to $(git rev-parse --git-path maestro-runs), or $TMPDIR outside git;
# the newest 50 are kept.
[ $# -gt 0 ] || { echo "run.sh: usage: run.sh <command> [args...]" >&2; exit 2; }
dir=$(git rev-parse --path-format=absolute --git-path maestro-runs 2>/dev/null) || dir=${TMPDIR:-/tmp}/maestro-runs
mkdir -p "$dir" || exit 2
log=$dir/$(date +%Y%m%d-%H%M%S)-$$.log
start=$(date +%s)
"$@" >"$log" 2>&1
code=$?
elapsed=$(($(date +%s) - start))
ls -t "$dir"/*.log 2>/dev/null | tail -n +51 | while IFS= read -r old; do rm -f "$old"; done

esc=$(printf '\033')
LC_ALL=C sed "s/$esc\[[0-9;?]*[A-Za-z]//g" "$log" | awk -v ok=$((code == 0)) -f "$(dirname "$0")/digest.awk"
lines=$(wc -l <"$log" | tr -d ' ')
echo "run.sh: exit $code in ${elapsed}s; full output ($lines lines): $log"
exit $code
