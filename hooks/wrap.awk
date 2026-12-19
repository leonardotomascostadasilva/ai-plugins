# Reads a Claude Code PreToolUse payload and, for a Bash call that wrap.sh
# should wrap, prints an updatedInput that is the same tool_input with
# "sh '<run.sh>' " before the command. Prints nothing otherwise, which leaves
# the call as it is. A small JSON scanner, enough for the payload's shape.
{ s = s $0 "\n" }

function ws(i) { while (i <= n && substr(s, i, 1) ~ /[ \t\r\n]/) i++; return i }
# The index just past the string that starts at i.
function strend(i,   c) {
	for (i++; i <= n; i++) {
		c = substr(s, i, 1)
		if (c == "\\") i++
		else if (c == "\"") return i + 1
	}
	return 0
}
# The index just past the value that starts at i.
function valend(i,   c, depth) {
	c = substr(s, i, 1)
	if (c == "\"") return strend(i)
	if (c == "{" || c == "[") {
		for (depth = 0; i <= n; ) {
			c = substr(s, i, 1)
			if (c == "\"") { i = strend(i); if (!i) return 0; continue }
			if (c == "{" || c == "[") depth++
			else if ((c == "}" || c == "]") && --depth == 0) return i + 1
			i++
		}
		return 0
	}
	while (i <= n && substr(s, i, 1) !~ /[,}\] \t\r\n]/) i++
	return i
}
# Fills from[key] and to[key] with the span of each member value of the
# object that starts at i. Returns 0 on malformed input.
function members(i, from, to,   e, key) {
	split("", from); split("", to)
	i = ws(i + 1)
	while (i <= n) {
		if (substr(s, i, 1) == "}") return 1
		if (substr(s, i, 1) != "\"" || !(e = strend(i))) return 0
		key = substr(s, i + 1, e - i - 2)
		i = ws(e)
		if (substr(s, i, 1) != ":") return 0
		i = ws(i + 1)
		if (!(e = valend(i))) return 0
		from[key] = i; to[key] = e
		i = ws(e)
		if (substr(s, i, 1) == ",") i = ws(i + 1)
	}
	return 0
}
function value(from, to, key) { return (key in from) ? substr(s, from[key], to[key] - from[key]) : "" }

END {
	n = length(s)
	if (!members(ws(1), top, topend)) exit 0
	if (value(top, topend, "tool_name") != "\"Bash\"" || !("tool_input" in top)) exit 0
	start = top["tool_input"]; stop = topend["tool_input"]
	if (substr(s, start, 1) != "{" || !members(start, in_, inend)) exit 0
	if (value(in_, inend, "run_in_background") == "true") exit 0
	raw = value(in_, inend, "command")
	if (raw !~ /^".*"$/) exit 0
	raw = substr(raw, 2, length(raw) - 2)

	# Only \" may be escaped: any other escape (a newline, a tab, \u...) leaves
	# the command alone.
	t = raw; gsub(/\\"/, "", t)
	if (index(t, "\\")) exit 0
	cmd = raw; gsub(/\\"/, "\"", cmd)
	sub(/^[ \t]+/, "", cmd); sub(/[ \t]+$/, "", cmd)

	if (cmd ~ /[|&;<>`()]/) exit 0
	if (cmd !~ /^(go (test|build|vet)|pytest|python3? -m pytest|npm (test|t|run (test|build))|yarn (test|build)|pnpm (test|build)|npx (jest|vitest|tsc)|jest|vitest|tsc|dotnet (test|build)|cargo (test|build|check|clippy)|mvn|\.\/mvnw|gradle|\.\/gradlew|make|ctest|rspec|bundle exec rspec|mix test|phpunit|vendor\/bin\/phpunit)( |$)/) exit 0
	if (cmd ~ /(^| )(--watch|--watchAll|--pdb|--interactive)( |=|$)/) exit 0

	run = ENVIRON["MAESTRO_RUN_SH"]
	if (run == "" || index(run, "'")) exit 0
	prefix = "sh '" run "' "
	gsub(/\\/, "\\\\", prefix); gsub(/"/, "\\\"", prefix)

	obj = substr(s, start, in_["command"] - start) "\"" prefix raw "\"" substr(s, inend["command"], stop - inend["command"])
	printf "{\"hookSpecificOutput\":{\"hookEventName\":\"PreToolUse\",\"updatedInput\":%s}}\n", obj
}
