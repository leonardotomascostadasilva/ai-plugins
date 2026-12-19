#!/bin/sh
# Runs a build or test command, keeps its full output in a log and prints a
# short digest: on success the summary lines, on failure the problem lines with
# five lines of context, the summary and the last 15 lines. Exits with the
# command's code. Usage: sh run.sh <command> [args...]
# Logs go to $(git rev-parse --git-path maestro-runs), or $TMPDIR outside git;
# the newest 50 are kept.
[ $# -gt 0 ] || { echo "run.sh: usage: run.sh <command> [args...]" >&2; exit 2; }
dir=$(git rev-parse --git-path maestro-runs 2>/dev/null) || dir=${TMPDIR:-/tmp}/maestro-runs
mkdir -p "$dir" || exit 2
log=$dir/$(date +%Y%m%d-%H%M%S)-$$.log
start=$(date +%s)
"$@" >"$log" 2>&1
code=$?
elapsed=$(($(date +%s) - start))
ls -t "$dir"/*.log 2>/dev/null | tail -n +51 | while IFS= read -r old; do rm -f "$old"; done

esc=$(printf '\033')
sed "s/$esc\[[0-9;?]*[A-Za-z]//g" "$log" | awk -v ok=$((code == 0)) '
{ line[NR] = $0 }
function problem(s, l) {
	l = tolower(s)
	# A count of zero reports no problem: "0 errors", "Failed: 0".
	if (l ~ /(^|[^0-9])0 +(error|errors|failed|failures|failing)([^a-z]|$)/ || l ~ /(error|errors|failed|failures|failing) *[:=] *0([^0-9]|$)/) return 0
	return l ~ /(^|[^a-z])(error|errors|fail|failed|failure|failures|failing|exception|panic|fatal|assert[a-z]*|traceback)([^a-z]|$)/ ||
		s ~ /[A-Z][A-Za-z0-9_]*(Error|Exception)([^A-Za-z0-9_]|$)/ || s ~ /_test\.go:[0-9]+:/ || s ~ /^E[ \t]/ || s ~ /●|✗|✘|×/
}
function summary(s, l) {
	l = tolower(s)
	return l ~ /(^|[^a-z])(passed|failed|skipped|total|tests? run|test result|build succeeded|build failed)([^a-z]|$)/ ||
		l ~ /(warning|error)\(s\)/ || s ~ /^(ok|FAIL|PASS)([^A-Za-z]|$)/
}
END {
	n = 0
	for (i = 1; i <= NR; i++) if (summary(line[i])) s[++n] = i
	for (k = (n > 10 ? n - 9 : 1); k <= n; k++) keep[s[k]] = 1
	if (ok && n == 0) for (i = (NR > 3 ? NR - 2 : 1); i <= NR; i++) keep[i] = 1
	if (!ok) {
		shown = 0
		for (i = 1; i <= NR && shown < 80; i++) {
			if (!problem(line[i])) continue
			for (j = i; j <= i + 5 && j <= NR; j++) if (!keep[j]) { keep[j] = 1; shown++ }
		}
		for (i = (NR > 15 ? NR - 14 : 1); i <= NR; i++) keep[i] = 1
	}
	gap = 0; printed = 0
	for (i = 1; i <= NR; i++) {
		if (!keep[i]) { gap = 1; continue }
		if (gap && printed) print "  ..."
		gap = 0; printed = 1
		l = line[i]
		if (length(l) > 500) l = substr(l, 1, 500) " [cut]"
		print l
	}
}'
lines=$(wc -l <"$log" | tr -d ' ')
echo "run.sh: exit $code in ${elapsed}s; full output ($lines lines): $log"
exit $code
