# Guard rails

Two mistakes cost the most to undo: a commit on the default branch, and a secret in the history. Prose rules don't stop either one, because a reviewer only sees the change after the commit. These layers stop them before the commit. Each one is native to its tool, so it holds for people, Claude and CI alike.

| Layer | Stops | Where |
| --- | --- | --- |
| Branch protection | any push to the default branch, a force-push, its deletion | the GitHub repository |
| `pre-commit` hook | a commit on the default branch, a staged secret file, a secret in the staged lines | `.githooks/pre-commit` |
| `.gitignore` | adding local secret files by accident | `.gitignore` |
| Claude permissions | reading or editing the local secret files | `.claude/settings.json` |
| Maestro's guard hook | Claude committing or pushing on the default branch, `--no-verify` | `.claude/hooks/guard.sh` |

## The guard hook

Copy Maestro's `hooks/guard.sh` to `.claude/hooks/guard.sh` and merge `hooks/hooks.json` into `.claude/settings.json`. Before the command runs, it refuses Claude's `git commit` and `git push` on the default branch, a push to it, and `--no-verify`. Done when, on the default branch, `printf '{"tool_input":{"command":"git commit -m x"}}' | sh .claude/hooks/guard.sh` exits 2.

Secrets belong in the environment or a secret store: .NET user-secrets (`dotnet user-secrets set`), environment variables, or the platform's vault. `appsettings.json` stays in git and holds only configuration that is safe to publish. Don't block it. Only the local override files (`appsettings.*.Local.json`) and `.env` files stay out of git.

## The pre-commit hook

Write it to `.githooks/pre-commit`, make it executable (`chmod +x`, and `git update-index --chmod=+x .githooks/pre-commit` on Windows), and turn it on in each clone with `git config core.hooksPath .githooks`. Put that command in the repository's setup instructions (its README or contributing guide), so it runs in every clone and worktree. Adjust `files` to the repository's local secret files: Next.js and Vite projects commit `.env`, `.env.development` and `.env.production` with public values and keep secrets in `.env*.local`, so there replace `\.env(\.[^/]*)?` in `files` with `\.env[^/]*\.local`, and the `.env` lines of `.gitignore` with `.env*.local`. When a hook already exists (`.git/hooks/pre-commit`), copy its checks into this one, because `core.hooksPath` turns the old hook off.

```sh
#!/bin/sh
# Refuses a commit on the default branch, a staged local secret file and a
# staged secret.
files='(^|/)(\.env(\.[^/]*)?|appsettings\.[^/]*Local\.json|secrets\.json)$'

branch=$(git symbolic-ref -q --short HEAD)
default=$(git symbolic-ref -q --short refs/remotes/origin/HEAD)
default=${default#origin/}
if [ -n "$branch" ] && { [ "$branch" = main ] || [ "$branch" = master ] || [ "$branch" = "$default" ]; }; then
	echo "pre-commit: $branch is the default branch. Commit on a branch (git switch -c <name>) and open a pull request." >&2
	exit 1
fi

staged=$(git diff --cached --name-only --diff-filter=ACMR | grep -E "$files" | grep -vE '\.(example|sample|template)$')
if [ -n "$staged" ]; then
	echo "pre-commit: these files hold local secrets and stay out of git:" >&2
	echo "$staged" >&2
	echo "Unstage them (git restore --staged <file>) and keep the values in user-secrets or the environment." >&2
	exit 1
fi

if command -v gitleaks >/dev/null 2>&1; then
	if ! gitleaks git --pre-commit --staged --redact --no-banner --log-level warn --verbose .; then
		echo "pre-commit: gitleaks found a secret in the staged lines. Move it to user-secrets or the environment." >&2
		exit 1
	fi
else
	echo "pre-commit: gitleaks is not installed, so the staged lines were not scanned for secrets." >&2
fi
```

gitleaks prints each finding's file, line, rule and fingerprint, with the secret redacted. A finding that is not a secret goes in `.gitleaksignore` (its fingerprint) or behind a `gitleaks:allow` comment, after the user confirms it.

## .gitignore

```gitignore
.env
.env.*
!.env.example
!.env.sample
!.env.template
appsettings.*.Local.json
```

## Claude permissions

Merge into `.claude/settings.json`, committed so it applies to everyone:

```json
{
  "permissions": {
    "deny": [
      "Read(./.env)",
      "Read(./.env.*)",
      "Edit(./.env)",
      "Edit(./.env.*)",
      "Read(./**/appsettings.*.Local.json)",
      "Edit(./**/appsettings.*.Local.json)",
      "Read(./**/secrets.json)",
      "Edit(./**/secrets.json)"
    ]
  }
}
```

These rules cover Claude's file tools, not every shell command, so they keep a secret out of the conversation in the common case. The hook and the ignore rules are what keep it out of git.

## Branch protection

Only this layer holds against a push from a machine without the hook. It changes the remote project, so show the exact command and run it only once the user approves it. It needs admin rights on the project.

**GitHub** (a ruleset; private repositories need a paid plan):

```sh
gh api -X POST "repos/{owner}/{repo}/rulesets" --input - <<'JSON'
{
  "name": "Protect the default branch",
  "target": "branch",
  "enforcement": "active",
  "conditions": {"ref_name": {"include": ["~DEFAULT_BRANCH"], "exclude": []}},
  "rules": [
    {"type": "deletion"},
    {"type": "non_fast_forward"},
    {"type": "pull_request", "parameters": {
      "required_approving_review_count": 0,
      "dismiss_stale_reviews_on_push": true,
      "require_code_owner_review": false,
      "require_last_push_approval": false,
      "required_review_thread_resolution": false
    }}
  ]
}
JSON
```

Raise `required_approving_review_count` when more than one person merges. Check the result with `gh api "repos/{owner}/{repo}/rulesets"`.

**GitLab** protects the default branch by default. In **Settings → Repository → Protected branches**, set **Allowed to push and merge** to **No one**, and **Allowed to merge** to the roles that merge requests need.
