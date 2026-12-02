import tempfile
import tomllib
import unittest
from pathlib import Path
from install_codex import install, ROOT

ROLES = {"explorer", "requirements", "planner", "implementer", "reviewer", "verifier"}

class TeamTests(unittest.TestCase):
    def test_install_and_role_contract(self):
        with tempfile.TemporaryDirectory() as tmp:
            target = Path(tmp)
            self.assertEqual(install(target), 9)
            self.assertEqual(install(target), 9)
            self.assertTrue((target / ".agents/skills/engineering-mode/local_run.py").is_file())
            cfg = tomllib.loads((target / ".codex/config.toml").read_text())
            roles = cfg["agents"]
            self.assertTrue(ROLES <= set(roles))
            for role in ROLES:
                config = target / ".codex" / roles[role]["config_file"]
                data = tomllib.loads(config.read_text())
                self.assertTrue(data["developer_instructions"])
                self.assertEqual(data["sandbox_mode"], "workspace-write" if role in {"implementer", "verifier"} else "read-only")
                self.assertTrue((ROOT / "plugins/engineering/agents" / (role + ".md")).is_file())
            skill = (target / ".agents/skills/engineering-mode/SKILL.md").read_text()
            for role in ROLES:
                self.assertIn(role, skill)

    def test_refuses_existing_config(self):
        with tempfile.TemporaryDirectory() as tmp:
            target = Path(tmp)
            config = target / ".codex/config.toml"
            config.parent.mkdir()
            config.write_text("# existing settings")
            with self.assertRaises(FileExistsError):
                install(target)
            self.assertEqual(config.read_text(), "# existing settings")
            self.assertFalse((target / ".agents").exists())

if __name__ == "__main__":
    unittest.main()
