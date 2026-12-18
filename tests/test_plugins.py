import json
from pathlib import Path
import re
import unittest


ROOT = Path(__file__).resolve().parents[1]
PLUGIN = ROOT / "plugins" / "maestro"


def manifest(path):
    return json.loads(path.read_text())


class PluginTest(unittest.TestCase):
    def test_shared_skills(self):
        skills = PLUGIN / "skills"
        self.assertEqual({p.name for p in skills.iterdir()},
                         {"flow", "setup", "refine", "tasks", "diagnose", "implement", "verify", "review", "pr"})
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
                         set(skills.glob("*/SKILL.md")) - {flow})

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
        for path in ["hooks/hooks.json", codex["hooks"]]:
            hooks = manifest(PLUGIN / path)["hooks"]
            self.assertEqual(set(hooks), {"SessionStart", "SessionEnd",
                                          "SubagentStart", "SubagentStop"})
            for entries in hooks.values():
                self.assertEqual(entries[0]["hooks"][0]["type"], "command")

    def test_read_only_reviewer(self):
        content = (PLUGIN / "agents" / "reviewer.md").read_text()
        self.assertRegex(content, r"(?m)^tools: Read, Grep, Glob$")
        self.assertRegex(content, r"(?m)^model: sonnet$")
        self.assertLessEqual(len(content), 800)
        self.assertLessEqual(len(re.findall(r"\S+", content)), 90)
