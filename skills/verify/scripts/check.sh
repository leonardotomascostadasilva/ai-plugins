#!/usr/bin/env bash
# Runs the `checks` blocks of a Markdown file (or a whole plain file) and
# prints one line when all pass, or each open check with its reason, its log
# and a digest of at most 30 lines.
# Usage: bash check.sh [--only <id-prefix>] <file>
# Exit: 0 all pass, 1 some open, 2 a wrong call or file.
# Bash, not sh: each check runs in its own process group, which a timeout stops.
name=check.sh
fail() { echo "$name: $*"; exit 2; }
here=$(cd "$(dirname "$0")" && pwd)

only='' file=''
while [ $# -gt 0 ]; do
	case $1 in
	--only) [ $# -gt 1 ] && [ -n "$2" ] || fail "--only needs an id prefix"; only=$2; shift ;;
	-*) fail "unknown option $1" ;;
	*) [ -z "$file" ] || fail "give one checks file"; file=$1 ;;
	esac
	shift
done
[ -n "$file" ] || fail "usage: check.sh [--only <id-prefix>] <file>"
[ -r "$file" ] || fail "$file: cannot read it"

root=$(git rev-parse --show-toplevel 2>/dev/null) || fail "run check.sh inside a git repository"

# One line per check, fields split by \037: id, run, exit, timeout in seconds,
# then the contains and the absent texts, each list split by \036.
checks=$(tr -d '\r' <"$file" | awk -f "$here/checks.awk") || fail "$file: $checks"

logs=$(git rev-parse --path-format=absolute --git-path maestro-checks) && mkdir -p "$logs" || fail "cannot create the log directory"
esc=$(printf '\033')
set -m
total=0 open=()
while IFS=$'\037' read -r id run code timeout contains absent; do
	case $id in "$only"*) ;; *) continue ;; esac
	total=$((total + 1))
	log=$logs/$id.log
	flag=$logs/$id.timeout
	rm -f "$flag"
	(cd "$root" && exec sh -c "$run") </dev/null >"$log" 2>&1 &
	pid=$!
	(sleep "$timeout" && : >"$flag" && kill -TERM -"$pid" 2>/dev/null && sleep 2 && kill -KILL -"$pid" 2>/dev/null) >/dev/null 2>&1 &
	watcher=$!
	wait "$pid"
	got=$?
	kill -KILL -"$watcher" -"$pid" 2>/dev/null
	wait "$watcher" 2>/dev/null

	reasons=()
	if [ -e "$flag" ]; then
		reasons+=("timed out after ${timeout}s")
	elif [ "$got" != "$code" ]; then
		reasons+=("exit $got, want $code")
	fi
	text=$(LC_ALL=C sed "s/$esc\[[0-9;?]*[A-Za-z]//g" "$log")
	IFS=$'\036' read -r -a wanted <<<"$contains"
	for s in ${wanted[@]+"${wanted[@]}"}; do
		[[ $text == *"$s"* ]] || reasons+=("missing \"$s\"")
	done
	IFS=$'\036' read -r -a unwanted <<<"$absent"
	for s in ${unwanted[@]+"${unwanted[@]}"}; do
		[[ $text == *"$s"* ]] && reasons+=("unwanted \"$s\"")
	done
	[ ${#reasons[@]} -eq 0 ] && continue
	open+=("$id")
	joined=$(printf '; %s' "${reasons[@]}")
	printf 'open %s: %s\n  run: %s\n  log: %s\n' "$id" "${joined#; }" "$run" "$log"
	[ -n "$text" ] && printf '%s\n' "$text" | awk -v ok=0 -f "$here/digest.awk" |
		awk 'NR <= 30 { print "  | " $0 } NR == 31 { print "  | ... (see the log)"; exit }'
done <<<"$checks" 2>/dev/null # job control reports each stopped process group

scope=''
[ -n "$only" ] && scope=" (only \"$only\")"
[ "$total" -gt 0 ] || fail "no check id starts with \"$only\""
if [ ${#open[@]} -eq 0 ]; then
	echo "$name: $total of $total pass$scope"
	exit 0
fi
echo "$name: ${#open[@]} of $total open$scope: ${open[*]}"
exit 1
