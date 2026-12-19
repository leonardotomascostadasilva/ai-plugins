import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import tempfile
import unittest


ROOT = Path(__file__).resolve().parents[1]
PLUGIN = ROOT / "plugins" / "maestro"
# Skills invoked on their own, outside flow.
STANDALONE = {"token-audit"}


def manifest(path):
    return json.loads(path.read_text())


class PluginTest(unittest.TestCase):
    def test_shared_skills(self):
        skills = PLUGIN / "skills"
        self.assertEqual({p.name for p in skills.iterdir()},
                         {"flow", "setup", "refine", "tasks", "diagnose", "implement", "verify", "review", "pr",
                          "token-audit"})
        for directory in skills.iterdir():
            with self.subTest(skill=directory.name):
                content = (directory / "SKILL.md").read_text()
                _, frontmatter, body = content.split("---", 2)
                self.assertIn(f"name: {directory.name}", frontmatter.splitlines())
                self.assertRegex(frontmatter, r"(?m)^description: \S.+$")
                self.assertTrue(body.strip())
                self.assertLessEqual(len(content), 1100)
                self.assertLessEqual(len(content.split()), 130)

    def test_flow_links_installed_stages(self):
        skills = PLUGIN / "skills"
        flow = skills / "flow" / "SKILL.md"
        links = re.findall(r"\]\(([^)]+)\)", flow.read_text())
        self.assertEqual({(flow.parent / link).resolve() for link in links},
                         set(skills.glob("*/SKILL.md")) - {flow} - {skills / name / "SKILL.md" for name in STANDALONE})

    def test_provider_manifests(self):
        claude = manifest(PLUGIN / ".claude-plugin" / "plugin.json")
        codex = manifest(PLUGIN / ".codex-plugin" / "plugin.json")
        self.assertEqual(claude["name"], codex["name"])
        self.assertEqual(claude["version"], codex["version"])
        self.assertTrue((PLUGIN / codex["skills"]).is_dir())
        for path, provider in [(".claude-plugin/marketplace.json", "claude"),
                               (".agents/plugins/marketplace.json", "codex")]:
            catalog = manifest(ROOT / path)
            [entry] = catalog["plugins"]
            source = entry["source"]
            if provider == "codex":
                self.assertEqual(source["source"], "local")
                source = source["path"]
            self.assertEqual((ROOT / source).resolve(), PLUGIN)
            self.assertEqual(entry["name"], claude["name"])
        lifecycle = {"SessionStart", "SessionEnd", "SubagentStart", "SubagentStop"}
        for path, events in [("hooks/hooks.json", lifecycle | {"PreToolUse"}), (codex["hooks"], lifecycle)]:
            hooks = manifest(PLUGIN / path)["hooks"]
            self.assertEqual(set(hooks), events)
            for entries in hooks.values():
                self.assertEqual(entries[0]["hooks"][0]["type"], "command")
        [bash] = manifest(PLUGIN / "hooks" / "hooks.json")["hooks"]["PreToolUse"]
        self.assertEqual(bash["matcher"], "Bash")
        guard, wrap = bash["hooks"]
        self.assertEqual(guard["command"], 'sh "${CLAUDE_PLUGIN_ROOT}/hooks/guard.sh"')
        self.assertIn("maestro wrap", wrap["command"])

    def test_read_only_reviewer(self):
        content = (PLUGIN / "agents" / "reviewer.md").read_text()
        self.assertRegex(content, r"(?m)^tools: Read, Grep, Glob$")
        self.assertRegex(content, r"(?m)^model: sonnet$")
        self.assertRegex(content, r"(?m)^omitClaudeMd: true$")
        self.assertRegex(content, r"(?m)^effort: medium$")
        self.assertRegex(content, r"(?m)^maxTurns: \d+$")
        self.assertLessEqual(len(content), 800)
        self.assertLessEqual(len(re.findall(r"\S+", content)), 90)


def git_repo(tmp):
    git = lambda *args: subprocess.run(["git", "-C", tmp, *args], check=True, capture_output=True, text=True)
    git("init", "-q", "-b", "main")
    git("config", "user.email", "test@example.com")
    git("config", "user.name", "test")
    git("commit", "-q", "--allow-empty", "-m", "init")
    return git


class GuardTest(unittest.TestCase):
    SCRIPT = PLUGIN / "hooks" / "guard.sh"

    def guard(self, repo, command, env=None):
        payload = json.dumps({"tool_name": "Bash", "cwd": repo,
                              "tool_input": {"command": command, "description": "git commit and push"}})
        environ = {k: v for k, v in os.environ.items() if k != "MAESTRO_GUARD"}
        return subprocess.run(["sh", str(self.SCRIPT)], input=payload, capture_output=True, text=True,
                              env={**environ, **(env or {})}).returncode

    # (checkout, command, exit code): "main" has main checked out, "feat" is a
    # worktree of the same repository on a feature branch.
    CASES = [
        ("main", "git commit -m x", 2),
        ("main", "time git commit -m x", 2),
        ("main", "cd $UNSET_DIR && git commit -m x", 2),
        ("main", "git checkout src/a.go && git commit -am fix", 2),
        ("main", "git checkout . && git commit -am fix", 2),
        ("main", 'cat <<<"x"\ngit commit -m x', 2),
        ("main", 'git commit --allow-empty-message -m ""', 2),
        ("main", "git checkout feat && git commit -m x", 0),
        ("feat", 'cd "{root}/main" && git commit -m x', 2),
        ("feat", 'git -C "{root}/main" commit -m x', 2),
        ("feat", 'git push origin "main"', 2),
        ("feat", "git commit -S --no-verify -m x", 2),
        ("feat", "cd $UNSET_DIR && git commit -m x", 0),
        ("feat", 'cd ~ && cd "{root}/feat" && git commit -m x', 0),
        ("main", "git status\ngit commit -m x", 2),
        ("main", "git add . && \\\ngit commit -m x", 2),
        ("main", "git\tcommit -m x", 2),
        ("main", "GIT_TRACE=1 git commit -m 'it''s'", 2),
        ("main", "git push", 2),
        ("main", "git push origin HEAD", 2),
        ("main", "git checkout -b x; git checkout main; git commit -m y", 2),
        ("main", "git switch -c x && git commit -m y", 0),
        ("main", "git -C ../feat commit -m x", 0),
        ("main", "cd ../feat && git commit -m x", 0),
        ("main", "git worktree add ../wt -b x && cd ../wt && git commit -m x", 0),
        ("main", "git push -u origin feat", 0),
        ("main", "git log --oneline && git diff main", 0),
        ("main", 'grep -rn "git commit" docs', 0),
        ("main", 'git log --grep="git commit" -n 5', 0),
        ("main", 'gh pr create --body "then git push the branch"', 0),
        ("feat", "git -C ../main commit -m x", 2),
        ("feat", "cd ../main && git commit -m x", 2),
        ("feat", "git push origin main", 2),
        ("feat", "git push origin HEAD:main", 2),
        ("feat", "git push origin +HEAD:refs/heads/master", 2),
        ("feat", "git push origin --delete main", 2),
        ("feat", "git push --all origin", 2),
        ("feat", "git commit -m x && git push origin main", 2),
        ("feat", "git commit --no-verify -m x", 2),
        ("feat", "git commit -n -m x", 2),
        ("feat", "git commit -anm x", 2),
        ("feat", "git -c core.hooksPath=/dev/null commit -m x", 2),
        ("feat", "git push --no-verify origin feat", 2),
        ("feat", "git push -n origin feat", 0),
        ("feat", "git push -u origin feat", 0),
        ("feat", "git push origin fix/main", 0),
        ("feat", "git push origin feat && echo main", 0),
        ("feat", 'git commit -m "add -n flag; git push origin main"', 0),
        ("feat", "git commit -m \"$(cat <<'EOF'\nRefuse --no-verify\n\ngit push origin main\nEOF\n)\"", 0),
        ("feat", 'echo "café" && git commit -m "ü"', 0),
    ]

    def test_default_branch_and_skipped_hooks(self):
        with tempfile.TemporaryDirectory() as tmp:
            main = str(Path(tmp) / "main")
            os.mkdir(main)
            git = git_repo(main)
            git("worktree", "add", "-q", "-b", "feat", "../feat")
            for checkout, command, code in self.CASES:
                with self.subTest(checkout=checkout, command=command):
                    self.assertEqual(self.guard(str(Path(tmp) / checkout), command.replace("{root}", tmp)), code)
            self.assertEqual(self.guard(main, "git commit -m x", {"MAESTRO_GUARD": "0"}), 0)

    def test_every_awk(self):
        # macOS ships BWK awk, most Linux distributions mawk or gawk.
        found = [shutil.which(name) for name in ["original-awk", "nawk", "mawk", "gawk", "busybox"]]
        if not any(found):
            self.skipTest("no other awk installed")
        with tempfile.TemporaryDirectory() as tmp:
            main = str(Path(tmp) / "main")
            os.mkdir(main)
            git = git_repo(main)
            git("worktree", "add", "-q", "-b", "feat", "../feat")
            for path in filter(None, found):
                shim = Path(tmp) / "shim" / Path(path).name
                shim.mkdir(parents=True)
                if path.endswith("busybox"):
                    (shim / "awk").write_text(f'#!/bin/sh\nexec {path} awk "$@"\n')
                    (shim / "awk").chmod(0o755)
                else:
                    (shim / "awk").symlink_to(path)
                env = {"PATH": f"{shim}{os.pathsep}{os.environ['PATH']}"}
                for checkout, command, code in self.CASES:
                    with self.subTest(awk=path, checkout=checkout, command=command):
                        self.assertEqual(self.guard(str(Path(tmp) / checkout), command.replace("{root}", tmp), env), code)

    def test_outside_git(self):
        with tempfile.TemporaryDirectory() as tmp:
            self.assertEqual(self.guard(tmp, "git commit -m x"), 0)


class GuardRailsDocTest(unittest.TestCase):
    DOC = (PLUGIN / "skills" / "setup" / "guard-rails.md").read_text()

    def block(self, language):
        # The first block in that language: for sh, the hook itself.
        return re.findall(r"```" + language + r"\n(.*?)```", self.DOC, re.S)[0]

    def test_pre_commit_hook(self):
        with tempfile.TemporaryDirectory() as tmp:
            repo = Path(tmp)
            git = git_repo(tmp)
            hook = repo / ".githooks" / "pre-commit"
            hook.parent.mkdir()
            hook.write_text(self.block("sh"))
            hook.chmod(0o755)
            (repo / ".gitignore").write_text(self.block("gitignore"))
            git("config", "core.hooksPath", ".githooks")
            # A gitleaks stand-in that reports a leak when a staged line says so.
            bin_dir = repo / "bin"
            bin_dir.mkdir()
            fake = bin_dir / "gitleaks"
            fake.write_text("#!/bin/sh\n! git diff --cached | grep -q 'LE[A]K'\n")
            fake.chmod(0o755)
            env = {**os.environ, "PATH": f"{bin_dir}{os.pathsep}{os.environ['PATH']}"}
            commit = lambda: subprocess.run(["git", "-C", tmp, "commit", "-qm", "x"], env=env,
                                            capture_output=True, text=True)

            (repo / "a.txt").write_text("a")
            git("add", "a.txt")
            refused = commit()
            self.assertEqual(refused.returncode, 1)
            self.assertIn("main is the default branch", refused.stderr)
            git("switch", "-q", "-c", "feat")
            self.assertEqual(commit().returncode, 0)

            (repo / ".env").write_text("X=1")
            (repo / ".env.example").write_text("X=")
            (repo / ".env.sample").write_text("X=")
            (repo / "src").mkdir()
            (repo / "src" / "appsettings.json").write_text("{}")
            (repo / "src" / "appsettings.Development.Local.json").write_text("{}")
            git("add", "-A")
            self.assertEqual(git("diff", "--cached", "--name-only").stdout.split(),
                             [".env.example", ".env.sample", ".githooks/pre-commit", ".gitignore", "bin/gitleaks", "src/appsettings.json"])
            git("add", "-f", ".env", "src/appsettings.Development.Local.json")
            refused = commit()
            self.assertEqual(refused.returncode, 1)
            self.assertIn("src/appsettings.Development.Local.json", refused.stderr)
            git("restore", "--staged", ".env", "src/appsettings.Development.Local.json")
            self.assertEqual(commit().returncode, 0)

            (repo / "leak.py").write_text("token = 'LEAK'\n")
            git("add", "leak.py")
            refused = commit()
            self.assertEqual(refused.returncode, 1)
            self.assertIn("gitleaks found a secret", refused.stderr)

    def test_settings_and_ruleset(self):
        deny = json.loads(self.block("json"))["permissions"]["deny"]
        for path in ["./.env", "./.env.*", "./**/appsettings.*.Local.json", "./**/secrets.json"]:
            self.assertIn(f"Read({path})", deny)
            self.assertIn(f"Edit({path})", deny)
        ruleset = json.loads(self.DOC.split("<<'JSON'\n")[1].split("JSON\n")[0])
        self.assertEqual(ruleset["conditions"]["ref_name"]["include"], ["~DEFAULT_BRANCH"])
        self.assertEqual({rule["type"] for rule in ruleset["rules"]}, {"deletion", "non_fast_forward", "pull_request"})


class TokenAuditTest(unittest.TestCase):
    SCRIPT = PLUGIN / "skills" / "token-audit" / "scripts" / "audit.sh"

    def run_audit(self, repo):
        result = subprocess.run(["bash", str(self.SCRIPT), str(repo)], capture_output=True, text=True, check=True)
        return [line.split("\t") for line in result.stdout.splitlines()]

    def test_findings_are_deterministic_and_read_only(self):
        with tempfile.TemporaryDirectory() as tmp:
            repo = Path(tmp)
            git = lambda *args: subprocess.run(["git", "-C", tmp, *args], check=True, capture_output=True)
            git("init", "-q")
            git("config", "user.email", "test@example.com")
            git("config", "user.name", "test")
            (repo / "CLAUDE.md").write_text("@AGENTS.md\n")
            (repo / "AGENTS.md").write_text("Run `dotnet test`.\n" + "x" * 7000 + "\n")
            (repo / "App.csproj").write_text("<Project/>\n")
            (repo / "Migrations").mkdir()
            (repo / "Migrations" / "Init.Designer.cs").write_text("y" * 60000)
            (repo / "Generated.Designer.cs").write_text("z" * 60000)
            (repo / ".gitattributes").write_text("Generated.Designer.cs -diff\n")
            (repo / ".gitignore").write_text("obj/\n")
            (repo / "bin").mkdir()
            (repo / "bin" / "App.dll").write_text("binary")
            (repo / "obj").mkdir()
            (repo / ".mcp.json").write_text('{"mcpServers":{"a":{"command":"x"},"b":{"url":"y"}}}')
            git("add", "-A")
            git("commit", "-qm", "init")
            before = subprocess.run(["git", "-C", tmp, "status", "--porcelain"], capture_output=True, text=True).stdout

            findings = self.run_audit(repo)
            self.assertEqual(findings, self.run_audit(repo))
            self.assertEqual(before, subprocess.run(["git", "-C", tmp, "status", "--porcelain"],
                                                    capture_output=True, text=True).stdout)
            self.assertTrue(all(len(f) == 5 and f[0] in {"high", "medium", "low", "info"} for f in findings))
            got = {(f[0], f[1], f[2]) for f in findings}
            for want in [("medium", "always-loaded", "AGENTS.md"),
                         ("info", "always-loaded-total", "AGENTS.md CLAUDE.md"),
                         ("medium", "diff-noise", "Migrations/Init.Designer.cs"),
                         ("high", "build-output", "bin"),
                         ("low", "build-output", "obj"),
                         ("medium", "commands", "dotnet"),
                         ("info", "mcp-servers", ".mcp.json")]:
                self.assertIn(want, got)
            self.assertNotIn("Generated.Designer.cs", {f[2] for f in findings})
            self.assertIn("2 server(s)", next(f[3] for f in findings if f[1] == "mcp-servers"))

    def test_review_edge_cases(self):
        with tempfile.TemporaryDirectory() as tmp:
            repo = Path(tmp)
            git = lambda *args: subprocess.run(["git", "-C", tmp, *args], check=True, capture_output=True)
            git("init", "-q")
            git("config", "user.email", "test@example.com")
            git("config", "user.name", "test")
            self.assertIn(("info", "diff-noise", "HEAD"), {(f[0], f[1], f[2]) for f in self.run_audit(repo)})

            docs = repo / "docs"
            docs.mkdir()
            # Imports inside code are ignored; real ones are followed five levels, with .. resolved.
            (repo / "CLAUDE.md").write_text("```\n@docs/fenced.md\n```\nInline `@docs/span.md`.\n@docs/a.md\n"
                                            "Run `pytest` and grep -q in prose.\n")
            (docs / "fenced.md").write_text("f" * 30000)
            (docs / "span.md").write_text("s" * 30000)
            (docs / "a.md").write_text("@b.md\n")
            (docs / "b.md").write_text("@../docs/c.md\n")
            (docs / "c.md").write_text("@d.md\n")
            (docs / "d.md").write_text("d" * 9000)
            rules = repo / ".claude" / "rules" / "sub"
            rules.mkdir(parents=True)
            (rules / "big.md").write_text("r" * 7000)
            (rules / "scoped.md").write_text("---\npaths: src/**\n---\n" + "p" * 7000)
            (repo / "pyproject.toml").write_text("")
            (repo / "web").mkdir()
            (repo / "web" / "package.json").write_text("{}")
            (repo / "café.lock").write_text("c" * 9000)
            (repo / "bin").mkdir()
            (repo / "bin" / "setup").write_text("#!/bin/sh\n")
            (repo / "node_modules" / "x" / "build").mkdir(parents=True)
            (repo / ".gitignore").write_text("node_modules/\n")
            git("add", "-A")
            git("commit", "-qm", "init")

            findings = self.run_audit(repo)
            got = {(f[0], f[1], f[2]) for f in findings}
            total = next(f for f in findings if f[1] == "always-loaded-total")
            self.assertEqual(total[2], ".claude/rules/sub/big.md CLAUDE.md docs/a.md docs/b.md docs/c.md docs/d.md")
            self.assertEqual(total[0], "medium")
            self.assertIn(("medium", "always-loaded", ".claude/rules/sub/big.md"), got)
            self.assertIn(("low", "diff-noise", "café.lock"), got)
            self.assertIn(("medium", "commands", "python"), got)
            self.assertIn(("medium", "commands", "node"), got)
            self.assertNotIn("bin", {f[2] for f in findings if f[1] == "build-output"})
            self.assertEqual([f[2] for f in findings if f[1] == "build-output"], ["node_modules"])
