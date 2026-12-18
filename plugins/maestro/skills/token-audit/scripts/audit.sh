#!/usr/bin/env bash
# Deterministic token-consumption audit of a git repository.
#
# Usage: bash audit.sh [repository]   (defaults to the current directory)
#
# Prints one finding per line, tab-separated:
#   severity  check  subject  evidence  fix
# Severity is high, medium, low or info. The same tree gives the same output.
# The script only reads; it never changes the repository or writes files.
# Portable to bash 3.2 (macOS) and Git Bash; needs only git and POSIX tools.

set -u
LC_ALL=C
export LC_ALL

repo="${1:-.}"
cd "$repo" 2>/dev/null || { echo "audit: cannot enter $repo" >&2; exit 2; }
root="$(git rev-parse --show-toplevel 2>/dev/null)" || { echo "audit: not a git repository" >&2; exit 2; }
cd "$root" || exit 2
root="$(pwd -P)"

TAB="$(printf '\t')"
g() { git -c core.quotePath=false "$@"; }
finding() { # severity check subject evidence fix
	printf '%s\t%s\t%s\t%s\t%s\n' "$1" "$2" "$3" "$4" "$5"
}
bytes() { wc -c <"$1" 2>/dev/null | tr -d ' '; }
tokens() { echo $(( ($1 + 3) / 4 )); }

# Repository-relative form of a path, with . and .. resolved; nothing when the
# file is missing or outside the repository.
relpath() {
	[ -f "$1" ] || return 0
	d="$(cd "$(dirname "$1")" 2>/dev/null && pwd -P)" || return 0
	case "$d/" in
	"$root"/*) ;;
	*) return 0 ;;
	esac
	p="${d#"$root"}/$(basename "$1")"
	printf '%s\n' "${p#/}"
}

# @imports of a file, resolved relative to it. Claude Code ignores them inside
# fenced code blocks and inline code spans.
imports_of() {
	dir="$(dirname "$1")"
	awk '/^[[:space:]]*(```|~~~)/ { fence = !fence; next } !fence' "$1" 2>/dev/null | sed 's/`[^`]*`//g' |
		grep -oE '(^|[[:space:]])@[A-Za-z0-9_./-]+' | sed 's/^[[:space:]]*@//' |
		while IFS= read -r ref; do
			case "$ref" in
			/*) relpath "$ref" ;;
			*) relpath "$dir/$ref" ;;
			esac
		done
}

# Instruction files every session and subagent loads: the root files, rules
# without a paths: scope (recursively) and up to five levels of @imports.
seed="$(
	for f in CLAUDE.md .claude/CLAUDE.md CLAUDE.local.md AGENTS.md; do
		[ -f "$f" ] && printf '%s\n' "$f"
	done
	[ -d .claude/rules ] && find .claude/rules -type f -name '*.md' | sed 's#^\./##' | sort | while IFS= read -r f; do
		awk 'NR == 1 && $0 != "---" { exit } NR > 1 && $0 == "---" { exit } NR > 1 && /^paths:/ { scoped = 1 } END { exit !scoped }' "$f" ||
			printf '%s\n' "$f"
	done
)"
instructions="$seed"
level="$seed"
depth=0
while [ -n "$level" ] && [ "$depth" -lt 5 ]; do
	new="$(printf '%s\n' "$level" | while IFS= read -r f; do [ -n "$f" ] && imports_of "$f"; done | sort -u |
		while IFS= read -r f; do
			printf '%s\n' "$instructions" | grep -qxF -- "$f" || printf '%s\n' "$f"
		done)"
	instructions="$(printf '%s\n%s\n' "$instructions" "$new")"
	level="$new"
	depth=$((depth + 1))
done
instructions="$(printf '%s\n' "$instructions" | grep -v '^$' | sort -u)"

total=0
while IFS= read -r f; do
	[ -n "$f" ] || continue
	size="$(bytes "$f")"
	total=$((total + size))
	[ "$size" -gt 6000 ] && finding medium always-loaded "$f" \
		"$size bytes, ~$(tokens "$size") tokens in every session and subagent" \
		"Keep rules and commands here; move reference material to docs/ and link it so it is read on demand"
done <<EOF
$instructions
EOF
if [ "$total" -gt 25000 ]; then
	sev=high
elif [ "$total" -gt 10000 ]; then
	sev=medium
else
	sev=info
fi
finding "$sev" always-loaded-total "$(printf '%s\n' "$instructions" | tr '\n' ' ' | sed 's/ *$//')" \
	"$total bytes, ~$(tokens "$total") tokens before the first prompt" \
	"Aim for under ~10 KB across CLAUDE.md, AGENTS.md, unscoped rules and their imports"

# Nested instruction files load when the agent works in their directory.
g ls-files -- '*/CLAUDE.md' '*/AGENTS.md' | grep -v '^\.claude/CLAUDE\.md$' | while IFS= read -r f; do
	size="$(bytes "$f")"
	[ "$size" -gt 4000 ] && finding low nested-instructions "$f" \
		"$size bytes, loaded whenever files under $(dirname "$f") are read" "Trim it or link details from it"
done

# Generated or very large committed text files that diffs show in full.
generated='(\.Designer\.cs|ModelSnapshot\.cs|\.g\.cs|\.g\.i\.cs|\.min\.(js|css)|\.map|\.snap|\.lock|package-lock\.json|npm-shrinkwrap\.json|pnpm-lock\.yaml|packages\.lock\.json|go\.sum)$|(^|/)[Mm]igrations/'
if g rev-parse -q --verify HEAD >/dev/null; then
	g ls-tree -r -l -z --full-tree HEAD | while IFS= read -r -d '' record; do
		meta="${record%%"$TAB"*}"
		path="${record#*"$TAB"}"
		size="${meta##* }"
		case "$size" in '' | *[!0-9]*) continue ;; esac
		if { [ "$size" -gt 8192 ] && printf '%s\n' "$path" | grep -qE "$generated"; } || [ "$size" -gt 262144 ]; then
			printf '%s\t%s\n' "$size" "$path"
		fi
	done | {
		shown=0
		more=0
		while IFS="$TAB" read -r size path; do
			[ "$(g --literal-pathspecs ls-files --eol -- "$path" | awk '{ print $1 }')" = "i/-text" ] && continue
			case "$(g --literal-pathspecs check-attr diff -- "$path")" in
			*": diff: unset") continue ;;
			esac
			if [ "$shown" -ge 30 ]; then
				more=$((more + 1))
				continue
			fi
			shown=$((shown + 1))
			sev=low
			[ "$size" -gt 50000 ] && sev=medium
			finding "$sev" diff-noise "$path" "$size bytes of text shown in full by git diff and review packets" \
				"If generated, add '$path -diff' or a matching glob to .gitattributes"
		done
		[ "$more" -gt 0 ] && finding low diff-noise "..." "$more more generated or large text files" \
			"Cover them with globs in .gitattributes"
	}
else
	finding info diff-noise "HEAD" "no commits yet, so committed files were not checked" "Run again after the first commit"
fi

# Build and dependency output the agent can wander into. One traversal; a
# match is not descended, so output nested in another output is not listed.
denied() { # is there a Read rule naming $1 inside a permissions.deny list?
	for f in .claude/settings.json .claude/settings.local.json; do
		[ -f "$f" ] || continue
		awk '/"deny"[[:space:]]*:/ { on = 1 } on { print } on && /\]/ { on = 0 }' "$f" |
			grep 'Read(' | grep -qF -- "$1" && return 0
	done
	return 1
}
always_output='^(node_modules|obj|__pycache__|\.venv|venv|TestResults|\.gradle|\.next|\.nuxt)$'
artifact='\.(dll|exe|pdb|class|jar|war|o|so|dylib|a|lib|pyc|pyo|whl|nupkg|cache)$'
find . -path ./.git -prune -o -type d \( -name bin -o -name obj -o -name node_modules -o -name dist \
	-o -name build -o -name out -o -name target -o -name .venv -o -name venv -o -name __pycache__ \
	-o -name coverage -o -name TestResults -o -name .next -o -name .nuxt -o -name .gradle \) -prune -print 2>/dev/null |
	sed 's#^\./##' | awk -F/ '{ print $NF "\t" $0 }' | sort -t "$TAB" -k1,1 -k2,2 |
	{
		last="" unignored="" committed="" ignored="" count=0
		emit() { # name, first unignored, first committed artifact dir, first ignored dir, ignored count
			[ -n "$1" ] || return 0
			if [ -n "$3" ]; then
				finding high build-output "$3" "build artifacts under $1/ are committed, so search and diffs include them" \
					"git rm -r --cached the artifacts and add $1/ to .gitignore"
			elif [ -n "$2" ]; then
				finding high build-output "$2" "$1/ is not ignored by git, so search and diffs include it" \
					"Add $1/ to .gitignore if it is build output"
			elif [ -n "$4" ] && ! denied "$1"; then
				finding low build-output "$4" "$5 $1/ folder(s), ignored by git, but Read is not denied" \
					"Add \"Read(./**/$1/**)\" to permissions.deny in .claude/settings.json"
			fi
		}
		while IFS="$TAB" read -r name dir; do
			if [ "$name" != "$last" ]; then
				emit "$last" "$unignored" "$committed" "$ignored" "$count"
				last="$name" unignored="" committed="" ignored="" count=0
			fi
			files="$(g --literal-pathspecs ls-files -- "$dir" | head -n 200)"
			if [ -n "$files" ]; then
				# A committed bin/ of scripts is source; only artifacts count.
				if printf '%s\n' "$name" | grep -qE "$always_output" || printf '%s\n' "$files" | grep -qE "$artifact"; then
					[ -n "$committed" ] || committed="$dir"
				fi
			elif g check-ignore -q "$dir/"; then
				[ -n "$ignored" ] || ignored="$dir"
				count=$((count + 1))
			else
				[ -n "$unignored" ] || unignored="$dir"
			fi
		done
		emit "$last" "$unignored" "$committed" "$ignored" "$count"
	}

# Test and build commands: documented in the always-loaded instructions, with
# quiet flags on the same line as the command.
command_lines() {
	printf '%s\n' "$instructions" | while IFS= read -r f; do [ -f "$f" ] && cat "$f"; done | grep -E -- "$1"
}
stack_check() { # stack command-pattern quiet-pattern example
	lines="$(command_lines "$2")"
	if [ -z "$lines" ]; then
		finding medium commands "$1" "no $1 test or build command in the always-loaded instructions" \
			"Document the exact targeted command, e.g. $4"
	elif ! printf '%s\n' "$lines" | grep -qE -- "$3"; then
		finding medium commands "$1" "$1 commands are documented without quiet flags" "Prefer $4"
	fi
}
has() { # a file with one of these names at the root or in any directory
	[ -n "$(for n in "$@"; do g ls-files -- "$n" "*/$n"; done | grep -v 'node_modules/' | head -n 1)" ]
}
has '*.sln' '*.slnx' '*.csproj' '*.fsproj' && stack_check dotnet 'dotnet (test|build)' \
	'(-v q|--verbosity q|verbosity=minimal|-clp:ErrorsOnly|--nologo)' \
	'dotnet test --filter <Class> --nologo -v q --logger "console;verbosity=minimal"'
has package.json && stack_check node '(npm|pnpm|yarn|bun)( run)? test|npx (vitest|jest)|(^|[^a-z])(vitest|jest)( |$)' \
	'(--silent|--reporter|[[:space:]]-s([[:space:]]|$)|--quiet|--run)' 'npm test --silent -- <file>'
has pyproject.toml setup.py pytest.ini tox.ini && stack_check python '(^|[^a-z])pytest( |$)|python3? -m (pytest|unittest)' \
	'([[:space:]]-q([[:space:]]|$)|--quiet|--tb=(short|line))' 'pytest -q --tb=short <path>'
has pom.xml && stack_check maven '(^|[^a-z])(mvn|mvnw) ' '([[:space:]]-q([[:space:]]|$)|--quiet)' 'mvn -q test -Dtest=<Class>'
has build.gradle build.gradle.kts && stack_check gradle '(^|[^a-z])(gradle|gradlew) [a-zA-Z:]' \
	'([[:space:]]-q([[:space:]]|$)|--quiet)' './gradlew test -q --tests <Class>'
has go.mod && [ -z "$(command_lines '(^|[^a-z])go test ')" ] && finding low commands go \
	"no go test command in the always-loaded instructions" "Document the targeted command, e.g. go test ./pkg/... -run <Test>"

# Every MCP server adds its tool definitions to the context.
for f in .mcp.json .codex/config.toml .cursor/mcp.json; do
	[ -f "$f" ] || continue
	case "$f" in
	*.toml) n="$(grep -cE '^\[mcp_servers\.[^].]+\]' "$f")" ;;
	*) n="$(grep -oE '"(command|url)"[[:space:]]*:' "$f" | wc -l | tr -d ' ')" ;;
	esac
	[ "$n" -gt 0 ] && finding info mcp-servers "$f" "$n server(s) configured for the project" \
		"Keep only servers the work uses; disable the rest per session"
done

exit 0
