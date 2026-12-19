# The lines of a command's output worth reading. Set ok=1 for a passing
# command: its summary lines. Otherwise the problem lines with five lines of
# context, at most 80, the summary and the last 15 lines.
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

}
