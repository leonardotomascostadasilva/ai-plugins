#!/usr/bin/env bash
# Maestro factory: runs approved tickets one at a time, each in a fresh headless
# session (claude -p --agent maestro:maestro), so no ticket inherits another's
# context and nobody has to /clear between them.
#
# Usage: factory.sh [--dry-run] <ticket>... [-- <claude args>]
#   <ticket>  a ticket file, a directory of ticket files (taken in name order,
#             which tasks numbers in dependency order), or a tracker reference
#             such as #12. Give them blockers first.
#   --dry-run print the tickets and the prompt, run nothing.
#   -- ...    arguments for claude in place of the default
#             --permission-mode acceptEdits.
#
# Each ticket's session ends with a line "MAESTRO-RESULT: done|blocked|failed
# [reason]". The factory stops at the first ticket that is not done, because
# later tickets may depend on it. Results go to a ledger in the git directory;
# a ticket the ledger marks done is skipped on the next run, so rerunning the
# same command resumes. Exit: 0 all done, 1 a ticket blocked or failed,
# 2 a usage or setup error.
set -u

die() { echo "factory: $*" >&2; exit 2; }

dry=0
tickets=()
claude_args=()
while [ $# -gt 0 ]; do
	case $1 in
	--dry-run) dry=1 ;;
	--) shift; claude_args=("$@"); break ;;
	-h|--help) sed -n '2,20p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
	-*) die "unknown option $1" ;;
	*) tickets+=("$1") ;;
	esac
	shift
done
[ ${#tickets[@]} -gt 0 ] || die "usage: factory.sh [--dry-run] <ticket>... [-- <claude args>]"
[ ${#claude_args[@]} -gt 0 ] || claude_args=(--permission-mode acceptEdits)

root=$(git rev-parse --show-toplevel 2>/dev/null) || die "not inside a git repository"
cd "$root" || exit 2

# Expand directories into their ticket files; keep files repository-relative.
queue=()
for t in "${tickets[@]}"; do
	if [ -d "$t" ]; then
		found=0
		while IFS= read -r f; do queue+=("${f#./}"); found=1; done < <(find "$t" -maxdepth 1 -type f -name '*.md' | LC_ALL=C sort)
		[ $found = 1 ] || die "no ticket files in $t"
	elif [ -f "$t" ]; then
		queue+=("${t#./}")
	else
		queue+=("$t")
	fi
done

branch=$(git symbolic-ref --quiet --short HEAD) || die "HEAD is detached; switch to a work branch first"
default=$(git symbolic-ref --quiet --short refs/remotes/origin/HEAD 2>/dev/null)
default=${default#origin/}
case $branch in "$default"|main|master) die "on the default branch ($branch); switch to a work branch first" ;; esac
[ -z "$(git status --porcelain --untracked-files=no)" ] || die "tracked changes are not committed; commit or stash them first"

state=$(git rev-parse --path-format=absolute --git-path maestro-factory)
ledger=$state/ledger.tsv

is_done() { [ -f "$ledger" ] && awk -F '\t' -v t="$1" '$1 == t { s = $2 } END { exit s != "done" }' "$ledger"; }

prompt_for() {
	cat <<EOF
Factory window. Ticket: $1

The ticket is approved and you are authorized to implement it on the current branch ($branch). Run implement, verify and review for this ticket only, following your skills; fix what verify or review finds and commit the fixes. Do not open a pull request. Criteria marked (manual) are for a person: list them under Open in the handoff; they do not block.

Write the handoff, then end your reply with exactly one last line:
MAESTRO-RESULT: done
or MAESTRO-RESULT: blocked <what the user must decide>
or MAESTRO-RESULT: failed <what went wrong>
EOF
}

if [ $dry = 1 ]; then
	for t in "${queue[@]}"; do
		if is_done "$t"; then echo "skip   $t (done in the ledger)"; else echo "run    $t"; fi
	done
	echo "claude -p <prompt> --agent maestro:maestro ${claude_args[*]}"
	echo "--- prompt for ${queue[0]}:"
	prompt_for "${queue[0]}"
	exit 0
fi

command -v claude >/dev/null 2>&1 || die "claude is not on PATH"
mkdir -p "$state/logs" || exit 2

total=${#queue[@]}
n=0
for t in "${queue[@]}"; do
	n=$((n + 1))
	if is_done "$t"; then echo "[$n/$total] $t: done earlier, skipped"; continue; fi
	log=$state/logs/$(date +%Y%m%d-%H%M%S)-$$-$n.log
	echo "[$n/$total] $t: running (log: $log)"
	start=$(date +%s)
	claude -p "$(prompt_for "$t")" --agent maestro:maestro "${claude_args[@]}" </dev/null >"$log" 2>&1
	code=$?
	elapsed=$(($(date +%s) - start))

	line=$(grep -E '^[[:space:]*`]*MAESTRO-RESULT:' "$log" | tail -n 1 | sed -E 's/^[[:space:]*`]*MAESTRO-RESULT:[[:space:]]*//; s/[*`[:space:]]+$//')
	status=${line%% *}
	reason=${line#"$status"}
	reason=${reason# }
	case $status in
	done|blocked|failed) ;;
	*) status=failed; reason="no MAESTRO-RESULT line (claude exit $code)" ;;
	esac
	if [ "$status" = done ] && [ -n "$(git status --porcelain --untracked-files=no)" ]; then
		status=failed; reason="reported done but left uncommitted changes"
	fi

	printf '%s\t%s\t%s\t%s\t%s\n' "$t" "$status" "$(date +%Y-%m-%dT%H:%M:%S)" "$log" "$reason" >>"$ledger"
	echo "[$n/$total] $t: $status in ${elapsed}s${reason:+: $reason}"
	if [ "$status" != done ]; then
		echo "factory: stopped at $t. Handoff: $(git rev-parse --path-format=absolute --git-path maestro-handoff.md)"
		exit 1
	fi
done
echo "factory: all $total tickets done on $branch. Next window: pr."
