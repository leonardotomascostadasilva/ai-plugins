import json
from pathlib import Path
import re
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
        [wrap] = manifest(PLUGIN / "hooks" / "hooks.json")["hooks"]["PreToolUse"]
        self.assertEqual(wrap["matcher"], "Bash")
        self.assertIn("maestro wrap", wrap["hooks"][0]["command"])

    def test_read_only_reviewer(self):
        content = (PLUGIN / "agents" / "reviewer.md").read_text()
        self.assertRegex(content, r"(?m)^tools: Read, Grep, Glob$")
        self.assertRegex(content, r"(?m)^model: sonnet$")
        self.assertRegex(content, r"(?m)^omitClaudeMd: true$")
        self.assertRegex(content, r"(?m)^effort: medium$")
        self.assertRegex(content, r"(?m)^maxTurns: \d+$")
        self.assertLessEqual(len(content), 800)
        self.assertLessEqual(len(re.findall(r"\S+", content)), 90)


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
