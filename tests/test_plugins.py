import json
import os
import random
from pathlib import Path
import re
import shutil
import subprocess
import tempfile
import time
import unittest


ROOT = Path(__file__).resolve().parents[1]
PLUGIN = ROOT / "plugins" / "maestro"
# Skills the user runs on their own, outside the maestro agent's workflow.
STANDALONE = {"setup", "token-audit"}
SCRIPTS = PLUGIN / "skills" / "verify" / "scripts"


def manifest(path):
    return json.loads(path.read_text())


class PluginTest(unittest.TestCase):
    def test_shared_skills(self):
        skills = PLUGIN / "skills"
        self.assertEqual({p.name for p in skills.iterdir()},
                         {"setup", "refine", "tasks", "diagnose", "implement", "verify", "review", "pr",
                          "token-audit"})
        for directory in skills.iterdir():
            with self.subTest(skill=directory.name):
                content = (directory / "SKILL.md").read_text()
                _, frontmatter, body = content.split("---", 2)
                self.assertIn(f"name: {directory.name}", frontmatter.splitlines())
                self.assertRegex(frontmatter, r"(?m)^description: \S.+$")
                # A plain YAML scalar cannot hold ": " or start with a quote.
                description = re.search(r"(?m)^description: (.+)$", frontmatter)[1]
                self.assertNotIn(": ", description)
                self.assertTrue(body.strip())
                self.assertLessEqual(len(content), 1100)
                self.assertLessEqual(len(content.split()), 130)

    def test_maestro_agent_routes_every_stage(self):
        agent = (PLUGIN / "agents" / "maestro.md").read_text()
        _, frontmatter, body = agent.split("---", 2)
        self.assertIn("name: maestro", frontmatter.splitlines())
        self.assertIn("claude --agent maestro:maestro", frontmatter)
        self.assertLessEqual(len(body.split()), 250)
        for skill in (PLUGIN / "skills").iterdir():
            content = (skill / "SKILL.md").read_text()
            with self.subTest(skill=skill.name):
                if skill.name in STANDALONE:
                    # Only the user starts these.
                    self.assertIn("disable-model-invocation: true", content)
                else:
                    # The agent invokes each stage with the Skill tool.
                    self.assertNotIn("disable-model-invocation", content)
                    self.assertRegex(body, rf"\b{skill.name}\b")
        self.assertIn("/maestro:setup", body)

    def test_skill_scripts_exist(self):
        # Every ${CLAUDE_SKILL_DIR} path a skill names points at a real script.
        for skill in (PLUGIN / "skills").iterdir():
            content = (skill / "SKILL.md").read_text()
            for path in re.findall(r"\$\{CLAUDE_SKILL_DIR\}/(\S+?\.sh)", content):
                with self.subTest(skill=skill.name, path=path):
                    self.assertTrue((skill / path).resolve().is_file())

    def test_no_go_and_no_agent_layout(self):
        self.assertFalse((ROOT / "cmd").exists())
        self.assertFalse((ROOT / "go.mod").exists())
        self.assertEqual({p.name for p in PLUGIN.iterdir() if not p.name.startswith(".")},
                         {"agents", "hooks", "skills", "LICENSE-mattpocock-skills"})
        for path in PLUGIN.rglob("*"):
            if path.is_file() and path.suffix in {".md", ".json", ".sh", ".awk"}:
                with self.subTest(path=path.relative_to(PLUGIN)):
                    text = path.read_text()
                    self.assertNotRegex(text, r"maestro (run|check|stage|result|status|wrap|hook)\b")
                    self.assertNotIn("MAESTRO_LOG", text)

    def test_provider_manifests(self):
        claude = manifest(PLUGIN / ".claude-plugin" / "plugin.json")
        codex = manifest(PLUGIN / ".codex-plugin" / "plugin.json")
        self.assertEqual(claude["name"], codex["name"])
        self.assertEqual(claude["version"], codex["version"])
        self.assertTrue((PLUGIN / codex["skills"]).is_dir())
        self.assertNotIn("hooks", codex)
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
        hooks = manifest(PLUGIN / "hooks" / "hooks.json")["hooks"]
        self.assertEqual(set(hooks), {"PreToolUse"})
        [bash] = hooks["PreToolUse"]
        self.assertEqual(bash["matcher"], "Bash")
        [guard] = bash["hooks"]
        self.assertEqual(guard["command"], 'sh "${CLAUDE_PLUGIN_ROOT}/hooks/guard.sh"')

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


TICKET = """# 01: Reject a zero retry interval

- [ ] `--retry 0` exits 2 with a clear error

```checks
# prose and comments do not count
id: retry-zero
run: echo 'retry interval must be positive' >&2; exit 2
exit: 2
contains: retry interval must be positive

id: retry-positive
run: echo scheduled
absent: panic
```
"""


class CheckScriptTest(unittest.TestCase):
    """verify's check.sh: parsing, approval, verdicts and process cleanup."""

    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.dir = Path(self.tmp.name)
        git_repo(self.tmp.name)
        self.file = self.dir / "01.md"

    def tearDown(self):
        self.tmp.cleanup()

    def check(self, *args, file=None, text=None, cwd=None):
        if text is not None:
            self.file.write_text(text)
        result = subprocess.run(["bash", str(SCRIPTS / "check.sh"), *args, str(file or self.file)],
                                cwd=cwd or self.dir, capture_output=True, text=True, timeout=60)
        return result.returncode, result.stdout + result.stderr

    def parse(self, text):
        return subprocess.run(["awk", "-f", str(SCRIPTS / "checks.awk")], input=text, capture_output=True,
                              text=True)

    def test_parse(self):
        result = self.parse(TICKET)
        self.assertEqual(result.returncode, 0, result.stdout)
        self.assertEqual(result.stdout.splitlines(), [
            "retry-zero\x1fecho 'retry interval must be positive' >&2; exit 2\x1f2\x1f300\x1f"
            "retry interval must be positive\x1f",
            "retry-positive\x1fecho scheduled\x1f0\x1f300\x1f\x1fpanic",
        ])
        self.assertEqual(self.parse("id: a\nrun: true\ntimeout: 7\n").stdout, "a\x1ftrue\x1f0\x1f7\x1f\x1f\n")
        for text, want in [
            ("id: a\nrun: true\nexpect: 1\n", "unknown key"),
            ("id: a\nrun: true\n\nid: a\nrun: true\n", "repeated"),
            ("id: a\nid: b\nrun: true\n", "repeated"),
            ("id: Retry_Zero\nrun: true\n", "lowercase"),
            ("id: a\n", "no run"),
            ("run: true\n", "no id"),
            ("id: a\nrun: true\nexit: two\n", "exit"),
            ("id: a\nrun: true\nexit: 256\n", "exit"),
            ("id: a\nrun: true\nexit: -1\n", "exit"),
            ("id: a\nrun: true\ntimeout: 0\n", "timeout"),
            ("just prose\n", "key: value"),
            ("# only a comment\n", "no checks"),
            ("```checks\nid: a\nrun: true\n", "not closed"),
            ("```go\nfmt.Println()\n", "code block is not closed"),
            ("id: a\nrun: true\ncontains:\n", "needs text"),
            ("id: a\nrun: true\nabsent:   \n", "needs text"),
            ("id: a\nrun: true\nrun: false\n", "two runs"),
            # A checks block quoted inside another code block is text.
            ("````markdown\n```checks\nid: quoted\nrun: true\n```\n````\n", "no checks"),
            # Four spaces of indent make a fence plain text.
            ("    ```checks\nid: a\nrun: true\n    ```\n", "key: value"),
        ]:
            with self.subTest(text=text):
                result = self.parse(text)
                self.assertEqual(result.returncode, 2)
                self.assertIn(want, result.stdout)
        for text in ["id: a\nrun: true\nexit: 255\n",
                     "   ```checks\nid: a\nrun: true\n   ```\n",
                     "```\nid: quoted\nrun: true\n```\n\n```checks\nid: a\nrun: true\n```\n",
                     "```checks title\nid: a\nrun: true\n```\n",
                     "~~~checks\nid: a\nrun: true\n~~~\n",
                     "id: a\nrun: echo " + "x" * 100 * 1024 + "\n"]:
            with self.subTest(text=text[:60]):
                result = self.parse(text)
                self.assertEqual(result.returncode, 0, result.stdout[:200])
                self.assertEqual([line.split("\x1f")[0] for line in result.stdout.splitlines()], ["a"])

    def test_seeded_round_trip(self):
        # For any generated list of checks, in any layout, parsing gives the
        # list back. The seed is fixed, so the verdict is the same every run.
        rng = random.Random(1)
        chars = "abcXYZ019 :#`-_./'\"=é→"
        value = lambda: (rng.choice("abc") + "".join(rng.choice(chars) for _ in range(rng.randint(0, 10)))).strip()
        for _ in range(200):
            checks = []
            for i in range(rng.randint(1, 4)):
                checks.append({"id": f"{rng.choice(['a', 'z9', 'x-1'])}-{i}", "run": value(),
                               "exit": rng.choice([0, 0, rng.randint(1, 255)]),
                               "timeout": rng.choice([300, rng.randint(1, 3600)]),
                               "contains": [value() for _ in range(rng.randint(0, 2))],
                               "absent": [value() for _ in range(rng.randint(0, 2))]})
            text = ""
            for c in checks:
                lines = [f"id: {c['id']}", f"run: {c['run']}"]
                if c["exit"] or rng.random() < 0.5:
                    lines.append(f"exit: {c['exit']}")
                if c["timeout"] != 300 or rng.random() < 0.5:
                    lines.append(f"timeout: {c['timeout']}")
                rng.shuffle(lines)
                lines += [f"contains: {v}" for v in c["contains"]] + [f"absent: {v}" for v in c["absent"]]
                text += "# a comment\n" * rng.randint(0, 1) + "".join(" " * rng.randint(0, 2) + line + "\n" for line in lines)
                text += "\n" * rng.randint(1, 2)
            if rng.random() < 0.5:
                text = "# Ticket\n\nProse.\n\n```checks\n" + text + "```\n\nMore prose.\n"
            want = "".join("\x1f".join([c["id"], c["run"], str(c["exit"]), str(c["timeout"]),
                                         "\x1e".join(c["contains"]), "\x1e".join(c["absent"])]) + "\n" for c in checks)
            result = self.parse(text)
            self.assertEqual((result.returncode, result.stdout), (0, want), text)

    def test_approval_and_verdicts(self):
        touched = self.dir / "touched"
        text = TICKET + "\n```checks\nid: side-effect\nrun: touch " + str(touched) + "\n```\n"
        code, out = self.check(text=text)
        self.assertEqual(code, 3, out)
        self.assertIn("not approved", out)
        self.assertFalse(touched.exists(), "an unapproved check ran")
        code, out = self.check("--approve")
        self.assertEqual(code, 0, out)
        self.assertIn("approved 3 checks", out)
        code, out = self.check()
        self.assertEqual(code, 0, out)
        self.assertRegex(out, r"^check\.sh: 3 of 3 pass; checks [0-9a-f]{16}\n$")
        # Layout and prose do not change what was approved.
        code, out = self.check(text=text.replace("# prose and comments do not count\n", "") + "\nMore prose.\n")
        self.assertEqual(code, 0, out)
        # Weakening an approved check withholds the verdict again.
        code, out = self.check(text=text.replace("exit: 2\n", "", 1))
        self.assertEqual(code, 3, out)

        code, out = self.check("--approve", text="id: wrong-exit\nrun: echo FAILED: boom; exit 1\n\n"
                               "id: missing-text\nrun: echo hello\ncontains: goodbye\n\n"
                               "id: unwanted-text\nrun: echo panic: nil map\nabsent: panic\n\n"
                               "id: slow\nrun: sleep 5\ntimeout: 1\n\n"
                               "id: colour\nrun: printf '\\033[32mall green\\033[0m\\n'\ncontains: all green\n\n"
                               "id: far\nrun: printf '" + "x" * 9000 + "ready\\n'\ncontains: ready\n\n"
                               "id: root\nrun: pwd\ncontains: " + str(self.dir.resolve()) + "\n\n"
                               "id: fine\nrun: true\n")
        self.assertEqual(code, 0, out)
        code, out = self.check(cwd=self.dir)
        self.assertEqual(code, 1, out)
        for want in ["open wrong-exit: exit 1, want 0", "  | FAILED: boom",
                     'open missing-text: missing "goodbye"', 'open unwanted-text: unwanted "panic"',
                     "open slow: timed out after 1s",
                     "check.sh: 4 of 8 open: wrong-exit missing-text unwanted-text slow;"]:
            self.assertIn(want, out)
        for passing in ["colour", "far", "root", "fine"]:
            self.assertNotIn(f"open {passing}", out)
        # Checks run from the top of the working tree, wherever check.sh starts.
        (self.dir / "sub").mkdir()
        code, out = self.check("--only", "root", cwd=self.dir / "sub")
        self.assertEqual(code, 0, out)
        self.assertIn('1 of 1 pass (only "root")', out)
        self.assertEqual(self.check("--only", "zzz")[0], 2)

    def test_bad_calls(self):
        self.file.write_text("id: a\nrun: true\n")
        for args in [["--only"], ["--fast"], ["--approve", "--only", "x"]]:
            with self.subTest(args=args):
                self.assertEqual(self.check(*args)[0], 2)
        self.assertEqual(self.check(file=self.dir / "missing.md")[0], 2)
        with tempfile.TemporaryDirectory() as outside:
            code, out = self.check(cwd=outside)
            self.assertEqual(code, 2)
            self.assertIn("no git directory", out)

    def test_approval_is_recorded_once_and_shared_by_worktrees(self):
        self.file.write_text("id: a\nrun: true\n")
        subprocess.run(["git", "-C", self.tmp.name, "add", "-A"], check=True)
        subprocess.run(["git", "-C", self.tmp.name, "commit", "-qm", "ticket"], check=True)
        for _ in range(2):
            self.assertEqual(self.check("--approve")[0], 0)
        record = Path(subprocess.check_output(["git", "-C", self.tmp.name, "rev-parse", "--path-format=absolute",
                                               "--git-common-dir"], text=True).strip()) / "maestro-approved-checks"
        self.assertEqual(len(record.read_text().splitlines()), 1)
        other = self.dir / "wt"
        subprocess.run(["git", "-C", self.tmp.name, "worktree", "add", "-q", "-b", "wt", str(other)], check=True)
        self.assertEqual(self.check(file=other / "01.md", cwd=other)[0], 0)

    def test_stops_what_it_started(self):
        for name, run, timeout in [("left-behind", "sleep 30 & echo $! > {pid}", 10),
                                   ("timed-out", "sleep 30 & echo $! > {pid}; sleep 30", 1)]:
            with self.subTest(check=name):
                pid_file = self.dir / name
                self.file.write_text(f"id: {name}\nrun: {run.format(pid=pid_file)}\ntimeout: {timeout}\n")
                self.check("--approve")
                start = time.monotonic()
                self.check()
                self.assertLess(time.monotonic() - start, 6)
                pid = pid_file.read_text().strip()
                deadline = time.monotonic() + 2
                while True:  # a killed process waiting to be reaped counts as stopped
                    stat = subprocess.run(["ps", "-o", "stat=", "-p", pid], capture_output=True, text=True)
                    if stat.returncode != 0 or stat.stdout.strip().startswith("Z"):
                        break
                    self.assertLess(time.monotonic(), deadline, f"background process {pid} is still running")
                    time.sleep(0.05)

    def test_documented_checks_parse(self):
        skills = PLUGIN / "skills"
        for path, want in [(skills / "tasks" / "tickets.md", 3), (skills / "setup" / "coding-standards.md", 1)]:
            blocks = path.read_text().split("```checks\n")[1:]
            self.assertEqual(len(blocks), want, path)
            for block in blocks:
                body = block.split("```")[0]
                result = self.parse(body)
                self.assertEqual(result.returncode, 0, f"{result.stdout} in:\n{body}")

    def test_documented_mutation_recipes(self):
        doc = (PLUGIN / "skills" / "setup" / "coding-standards.md").read_text()
        section = doc.split("### Mutation testing")[1]
        block = section.split("```text\n")[1].split("```")[0]
        recipes = block.strip().split("\n\n")
        self.assertEqual(len(recipes), 3, "want the Go, Rust and Python recipes")
        # What makes each recipe fail closed: the variable it scopes by and,
        # for mutmut, which exits 0, the statuses it must not print.
        for recipe, (env, absent) in zip(recipes, [("$MAESTRO_BASE", ""), ("$MAESTRO_DIFF", ""),
                                                   ("$MAESTRO_CHANGED", "survived\x1eno tests")]):
            result = self.parse(recipe)
            self.assertEqual(result.returncode, 0, result.stdout)
            [line] = result.stdout.rstrip("\n").split("\n")  # splitlines would split at \x1e
            id_, run, exit_, timeout, contains, absent_ = line.split("\x1f")
            self.assertTrue(id_.startswith("t1-partial-"))
            self.assertEqual((exit_, timeout, absent_), ("0", "900", absent))
            self.assertIn(env, run)
            self.assertFalse(run.lstrip().startswith("!"))


class RunScriptTest(unittest.TestCase):
    """verify's run.sh: the digest keeps what matters and the exit code."""

    def run_sh(self, script):
        with tempfile.TemporaryDirectory() as tmp:
            result = subprocess.run(["sh", str(SCRIPTS / "run.sh"), "sh", "-c", script], cwd=tmp,
                                    capture_output=True, text=True, env={**os.environ, "TMPDIR": tmp})
            *digest, last = result.stdout.splitlines()
            log = Path(re.search(r": (/\S+\.log)$", last)[1])
            self.assertTrue(log.is_file())
            return result.returncode, digest, log.read_text()

    def test_success_shows_the_summary(self):
        code, digest, full = self.run_sh("for i in $(seq 1 50); do echo test_$i PASSED; done; echo '50 passed in 0.1s'")
        self.assertEqual(code, 0)
        # Summary lines only, the last ten of them: "PASSED" counts as one.
        self.assertEqual(digest[-1], "50 passed in 0.1s")
        self.assertEqual(len(digest), 10)
        self.assertEqual(len(full.splitlines()), 51)

    def test_failure_shows_problems_context_and_tail(self):
        code, digest, _ = self.run_sh("echo '0 errors so far'; for i in $(seq 1 40); do echo line $i; done; "
                                      "echo 'E   assert 1 == 2'; echo context; "
                                      "for i in $(seq 41 80); do echo line $i; done; echo '1 failed, 2 passed'; exit 3")
        self.assertEqual(code, 3)
        self.assertNotIn("0 errors so far", digest)
        self.assertIn("E   assert 1 == 2", digest)
        self.assertIn("context", digest)
        self.assertIn("  ...", digest)
        self.assertEqual(digest[-1], "1 failed, 2 passed")
        self.assertLess(len(digest), 30)

    def test_missing_command(self):
        with tempfile.TemporaryDirectory() as tmp:
            result = subprocess.run(["sh", str(SCRIPTS / "run.sh"), "no-such-command-here"], cwd=tmp,
                                    capture_output=True, text=True, env={**os.environ, "TMPDIR": tmp})
            self.assertEqual(result.returncode, 127)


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
