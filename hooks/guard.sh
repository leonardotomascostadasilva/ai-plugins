#!/bin/sh
# PreToolUse guard for Bash. Refuses, before the command runs:
# - git commit on the default branch (origin's HEAD, main or master);
# - git push to the default branch, or with no target from it;
# - --no-verify, commit -n and -c core.hooksPath, which skip the repository's
#   own git hooks.
# Exit 2 blocks the call and shows the reason to the agent. MAESTRO_GUARD=0 in
# the session's environment turns it off. It reads the command's text, so it
# guards against mistakes; branch protection on the remote is the boundary.
[ "$MAESTRO_GUARD" = 0 ] && exit 0
input=$(cat)

# The JSON string value of a key, still escaped.
field() {
	printf '%s' "$input" | sed -nE 's/.*"'"$1"'"[[:space:]]*:[[:space:]]*"(([^"\\]|\\.)*)".*/\1/p' | head -n 1
}
command=$(field command)
case $command in *git*) ;; *) exit 0 ;; esac

# Tokenizes the command as sh would, closely enough: decodes the JSON escapes,
# drops heredoc bodies and quoted text, splits commands at ; & | ( ) and
# newlines, follows cd and git -C, and prints one line per commit or push:
# fields separated by \037 (empty ones kept, unlike tabs):
#   kind, dir, branch it switched to, skips hooks, refspecs
# A push with --all or --mirror gets the refspec ALL.
actions=$(printf '%s' "$command" | awk '
function decode(s,   out, i, c, n) {
	out = ""
	for (i = 1; i <= length(s); i++) {
		c = substr(s, i, 1)
		if (c == "\\" && i < length(s)) {
			n = substr(s, ++i, 1)
			if (n == "n") c = "\n"; else if (n == "t") c = "\t"; else if (n == "r") c = ""; else c = n
		}
		out = out c
	}
	return out
}
# Quoted text stays one word, with its blanks and separators turned into
# \002 so it splits nothing; heredoc bodies disappear.
function unquote(s,   out, i, c, q, lines, n, k, line, delim) {
	n = split(s, lines, "\n")
	s = ""
	delim = ""
	for (k = 1; k <= n; k++) {
		line = lines[k]
		if (delim != "") {
			sub(/^[\t ]+/, "", line)
			if (line == delim) delim = ""
			continue
		}
		# <<EOF starts a heredoc; <<<word is a here-string.
		if (match(line, /(^|[^<])<<-?[ \t]*["\047]?[A-Za-z_][A-Za-z0-9_]*/)) {
			delim = substr(line, RSTART, RLENGTH)
			sub(/^[^<]?<<-?[ \t]*["\047]?/, "", delim)
		}
		s = s line "\n"
	}
	out = ""
	q = ""
	for (i = 1; i <= length(s); i++) {
		c = substr(s, i, 1)
		if (q == "") {
			if (c == "\047" || c == "\"") { q = c; out = out "\003"; continue }
			# A backslash keeps the next character; before a newline, it joins lines.
			if (c == "\\") { c = substr(s, ++i, 1); if (c != "\n") out = out c; continue }
			out = out c
		} else if (c == q) {
			q = ""
		} else {
			if (q == "\"" && c == "\\") c = substr(s, ++i, 1)
			out = out (index(" \t\n;&|(){}<>", c) ? "\002" : c)
		}
	}
	# \003 marks where a quote opened, so "" is still a word.
	gsub(/\003/, "", out)
	return out
}
# A word as the shell passes it on.
function plain(word) {
	gsub(/\002/, " ", word)
	return word
}
function join(base, path) {
	if (path ~ /^\// || base == "") return path
	return base "/" path
}
function words(cmd, w,   n) {
	gsub(/[\t\r]/, " ", cmd)
	n = split(cmd, w, " ")
	return n
}
function git(w, n, i,   sub_, d, skip, nv, j, a, refs, positional, branch, path) {
	d = dir
	skip = 0
	for (i++; i <= n; i++) {
		if (w[i] == "-C") { d = join(d, plain(w[++i])); continue }
		if (w[i] == "-c") { if (tolower(w[++i]) ~ /^core\.hookspath=/) skip = 1; continue }
		if (w[i] ~ /^-/) continue
		break
	}
	sub_ = w[i]
	if (sub_ == "switch" || sub_ == "checkout") {
		for (j = i + 1; j <= n; j++) {
			if (w[j] ~ /^-[bBcC]$/ || w[j] == "--create" || w[j] == "--force-create" || w[j] == "--orphan") { switched[d] = w[j + 1]; return }
			if (w[j] == "--") return
			# A branch, or a path to restore: the shell checks which.
			if (w[j] !~ /^-/) { switched[d] = "?" plain(w[j]); return }
		}
		return
	}
	if (sub_ == "worktree" && w[i + 1] == "add") {
		path = ""; branch = ""
		for (j = i + 2; j <= n; j++) {
			if (w[j] ~ /^-[bB]$/) { branch = w[++j]; continue }
			if (w[j] ~ /^-/) continue
			if (path == "") path = plain(w[j]); else if (branch == "") branch = w[j]
		}
		if (path != "" && branch != "") switched[join(d, path)] = branch
		return
	}
	if (sub_ == "commit") {
		for (j = i + 1; j <= n; j++) {
			if (w[j] ~ /^-[mFCct]$/ || w[j] == "--message" || w[j] == "--file") { j++; continue }
			if (w[j] == "--no-verify" || w[j] ~ /^-[A-Za-z]*n[A-Za-z]*$/) skip = 1
		}
		printf "commit\037%s\037%s\037%d\037\n", d, switched[d], skip
		return
	}
	if (sub_ == "push") {
		refs = ""; positional = 0
		for (j = i + 1; j <= n; j++) {
			a = w[j]
			if (a == "--no-verify") { skip = 1; continue }
			if (a == "--all" || a == "--mirror" || a == "--branches") { refs = refs " ALL"; continue }
			if (a == "-o" || a == "--push-option" || a == "--repo" || a == "--receive-pack" || a == "--exec") { j++; continue }
			if (a ~ /^-/) continue
			if (positional++ > 0) refs = refs " " plain(a)
		}
		printf "push\037%s\037%s\037%d\037%s\n", d, switched[d], skip, refs
	}
}
{ text = text (NR > 1 ? "\n" : "") $0 }
END {
	text = unquote(decode(text))
	gsub(/&&|\|\||[;&|(){}]/, "\n", text)
	n = split(text, cmds, "\n")
	dir = ""
	for (c = 1; c <= n; c++) {
		k = words(cmds[c], w)
		for (i = 1; i <= k && (w[i] == "" || w[i] ~ /^[A-Za-z_][A-Za-z0-9_]*=/ || w[i] ~ /^(command|env|time|nohup|sudo|xargs)$/); i++) ;
		if (i > k) continue
		if (w[i] == "cd") { dir = (i < k ? join(dir, plain(w[i + 1])) : ""); continue }
		if (w[i] == "git") git(w, k, i)
	}
}')
[ -n "$actions" ] || exit 0

cwd=$(field cwd)
[ -n "$cwd" ] && [ -d "$cwd" ] || cwd=$PWD
refuse() {
	echo "maestro guard: $1" >&2
	exit 2
}
sep=$(printf '\037')
printf '%s\n' "$actions" | {
	while IFS=$sep read -r kind dir switched skip refs; do
		case $dir in
		'~' | '~/'*) dir=$HOME${dir#\~} ;;
		/*) ;;
		'') dir=$cwd ;;
		*) dir=$cwd/$dir ;;
		esac
		# A directory the guard cannot resolve ($VAR, a typo): judge the cwd.
		[ -d "$dir" ] || dir=$cwd
		[ "$skip" = 1 ] && refuse "--no-verify, commit -n and -c core.hooksPath skip the repository's git hooks. Fix what the hook reports instead."
		git -C "$dir" rev-parse --git-dir >/dev/null 2>&1 || continue
		default=$(git -C "$dir" symbolic-ref -q --short refs/remotes/origin/HEAD 2>/dev/null)
		default=${default#origin/}
		# A checkout of a path restores files and leaves the branch as it is.
		case $switched in
		'?'*)
			switched=${switched#\?}
			git -C "$dir" rev-parse -q --verify "refs/heads/$switched" >/dev/null ||
				git -C "$dir" rev-parse -q --verify "refs/remotes/origin/$switched" >/dev/null ||
				switched=
			;;
		esac
		current=${switched:-$(git -C "$dir" symbolic-ref -q --short HEAD 2>/dev/null)}
		protected() {
			[ -n "$1" ] && { [ "$1" = "$default" ] || [ "$1" = main ] || [ "$1" = master ]; }
		}
		advice="Create a branch first (git switch -c <name>), commit there and open a pull request."
		if [ "$kind" = commit ]; then
			protected "$current" && refuse "$current is the default branch, so this session does not commit on it. $advice"
			continue
		fi
		[ -z "$refs" ] && protected "$current" && refuse "this pushes $current, the default branch. $advice"
		for ref in $refs; do
			[ "$ref" = ALL ] && refuse "--all and --mirror push the default branch too. Push one branch."
			target=${ref#+}
			target=${target#*:}
			target=${target#refs/heads/}
			[ "$target" = HEAD ] && target=$current
			protected "$target" && refuse "this pushes to $target, the default branch. $advice"
		done
	done
	exit 0
}
