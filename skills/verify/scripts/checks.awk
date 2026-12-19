# Parses checks: prints one line per check (see check.sh), or the first error
# and exits 2. In Markdown, only fenced blocks whose info string starts with
# the word "checks" count, and a block closes only on a bare fence of the same
# character at least as long as its opener, as in CommonMark, so a checks
# block quoted inside another code block stays text. A file without any code
# block is all checks.
function err(msg) { print msg; failed = 1; exit 2 }
function trim(s) { sub(/^[ \t]+/, "", s); sub(/[ \t]+$/, "", s); return s }
# The fence that opens or closes on this line: its marker, or "".
function fence(line,   rest, c, n) {
	# Not / {0,3}/: mawk cannot compile that interval here.
	if (!match(line, /^ ? ? ?(```+|~~~+)/)) return ""
	rest = substr(line, RSTART, RLENGTH)
	sub(/^ +/, "", rest)
	info = trim(substr(line, RSTART + RLENGTH))
	return rest
}
function finish() {
	if (!started) return
	started = 0
	if (id == "") err("a check has no id (run: \"" run "\")")
	if (run == "") err("check " id " has no run")
	out[++count] = id "\037" run "\037" code "\037" timeout "\037" contains "\037" absent
}
function line_of_checks(line,   key, value, colon) {
	line = trim(line)
	if (line == "") { finish(); return }
	if (line ~ /^#/) return
	colon = index(line, ":")
	if (!colon) err("line \"" line "\" is not key: value")
	key = trim(substr(line, 1, colon - 1))
	value = trim(substr(line, colon + 1))
	if (!started) { started = 1; id = ""; run = ""; code = 0; timeout = 300; contains = ""; absent = "" }
	if (key == "id") {
		if (value !~ /^[a-z0-9][a-z0-9-]*$/) err("id \"" value "\": use lowercase letters, digits and hyphens")
		if (id != "" || (value in seen)) err("id \"" value "\" is repeated")
		seen[value] = 1
		id = value
	} else if (key == "run") {
		if (run != "") err("check " id " has two runs")
		run = value
	} else if (key == "exit") {
		if (value !~ /^[0-9]+$/ || value + 0 > 255) err("check " id ": exit \"" value "\" is not a code from 0 to 255")
		code = value + 0
	} else if (key == "contains" || key == "absent") {
		if (value == "") err("check " id ": " key " needs text")
		if (key == "contains") contains = contains (contains == "" ? "" : "\036") value
		else absent = absent (absent == "" ? "" : "\036") value
	} else if (key == "timeout") {
		if (value !~ /^[0-9]+$/ || value + 0 <= 0) err("check " id ": timeout \"" value "\" is not a positive number of seconds")
		timeout = value + 0
	} else {
		err("check " id ": unknown key \"" key "\": use id, run, exit, contains, absent or timeout")
	}
}
{
	lines[NR] = $0
	marker = fence($0)
	if (open == "" && marker != "") {
		markdown = 1
		open = marker
		split(info, words, /[ \t]+/)
		if (words[1] == "checks") { in_checks = 1; body[++nbody] = "" }
	} else if (open != "" && marker != "" && info == "" && substr(marker, 1, 1) == substr(open, 1, 1) && length(marker) >= length(open)) {
		open = ""
		in_checks = 0
	} else if (in_checks) {
		body[++nbody] = $0
	}
}
END {
	if (failed) exit 2
	if (open != "") err(in_checks ? "a checks block is not closed" : "a code block is not closed")
	if (markdown) { for (i = 1; i <= nbody; i++) line_of_checks(body[i]) }
	else { for (i = 1; i <= NR; i++) line_of_checks(lines[i]) }
	finish()
	if (count == 0) err("no checks")
	for (i = 1; i <= count; i++) print out[i]
}
