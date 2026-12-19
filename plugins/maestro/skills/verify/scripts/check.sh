#!/usr/bin/env bash
# Runs the approved `checks` blocks of a Markdown file (or a whole plain file)
# and prints one line when all pass, or each open check with its reason, its
# log and a digest of at most 30 lines.
# Usage: bash check.sh [--approve | --only <id-prefix>] <file>
# Exit: 0 all pass, 1 some open, 2 a wrong call or file, 3 not approved.
# Approvals live in the git common directory, so worktrees share them. Bash,
# not sh: each check runs in its own process group, which a timeout stops.
name=check.sh
fail() { echo "$name: $*"; exit 2; }
here=$(cd "$(dirname "$0")" && pwd)

approve=0 only='' file=''
while [ $# -gt 0 ]; do
	case $1 in
	--approve) approve=1 ;;
	--only) [ $# -gt 1 ] && [ -n "$2" ] || fail "--only needs an id prefix"; only=$2; shift ;;
	-*) fail "unknown option $1" ;;
	*) [ -z "$file" ] || fail "give one checks file"; file=$1 ;;
	esac
	shift
done
[ -n "$file" ] || fail "usage: check.sh [--approve | --only <id-prefix>] <file>"
[ "$approve" = 1 ] && [ -n "$only" ] && fail "--approve covers the whole file, not --only"
[ -r "$file" ] || fail "$file: cannot read it"

common=$(git rev-parse --path-format=absolute --git-common-dir 2>/dev/null) &&
	root=$(git rev-parse --show-toplevel 2>/dev/null) ||
	fail "no git directory found: run check.sh inside a git repository, with git 2.31 or later; approvals are kept there"

# One line per check, fields split by \037: id, run, exit, timeout in seconds,
# then the contains and the absent texts, each list split by \036. These lines
# are what the approval covers: what the checks demand, not layout or prose.
checks=$(tr -d '\r' <"$file" | awk -f "$here/checks.awk") || fail "$file: $checks"
fp=$(printf '%s\n' "$checks" | git hash-object --stdin | cut -c1-16)
record=$common/maestro-approved-checks

if [ "$approve" = 1 ]; then
	grep -qx "$fp" "$record" 2>/dev/null || echo "$fp" >>"$record" || fail "cannot write $record"
	n=$(printf '%s\n' "$checks" | wc -l | tr -d ' ')
	[ "$n" = 1 ] && noun=check || noun=checks
	echo "$name: approved $n $noun, fingerprint $fp"
	exit 0
fi
if ! grep -qx "$fp" "$record" 2>/dev/null; then
	echo "$name: checks $fp are not approved; no verdict. Show them to the user, and after their approval run: bash '$0' --approve '$file'"
	exit 3
fi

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
	echo "$name: $total of $total pass$scope; checks $fp"
	exit 0
fi
echo "$name: ${#open[@]} of $total open$scope: ${open[*]}; checks $fp"
exit 1
