import tempfile
import subprocess
import sys
import json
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

    def test_installed_scheduler_cli(self):
        with tempfile.TemporaryDirectory(prefix="project with spaces ") as tmp:
            target = Path(tmp)
            install(target)
            runner = target / ".agents/skills/engineering-mode/local_run.py"
            spec = target / "draft.md"
            spec.write_text("Correct increment", encoding="utf-8")
            plan = target / "plan.json"
            plan.write_text(json.dumps([{"id":"fix","scope":"Correct increment","criteria":["test passes"]}]), encoding="utf-8")
            def call(action, *args, ok=True):
                result = subprocess.run([sys.executable, str(runner), str(target), "smoke", action, *args], capture_output=True, text=True, encoding="utf-8")
                self.assertEqual(result.returncode == 0, ok, result.stderr)
                return json.loads(result.stdout) if ok else None
            call("init", "--file", str(spec))
            call("plan", "--file", str(plan), ok=False)
            call("approve", "--confirm")
            call("plan", "--file", str(plan))
            call("claim")
            call("claim", ok=False)
            call("pass", "--task", "fix", "--attempt", "0", "--evidence", "fixture test")
            call("candidate", "--candidate", "diff1")
            call("review", "--candidate", "diff1", "--evidence", "fixture review")
            call("verification", "--candidate", "diff1", "--evidence", "fixture verification")
            self.assertTrue(call("status")["ready_for_review"])

    def test_upgrade_owned_file_but_preserve_user_changes(self):
        import hashlib
        with tempfile.TemporaryDirectory() as tmp:
            target = Path(tmp)
            install(target)
            skill = target / ".agents/skills/engineering-mode/SKILL.md"
            manifest = skill.parent / ".installed.json"
            old = b"previous release"
            skill.write_bytes(old)
            data = json.loads(manifest.read_text(encoding="utf-8"))
            data[skill.relative_to(target).as_posix()] = hashlib.sha256(old).hexdigest()
            manifest.write_text(json.dumps(data), encoding="utf-8")
            install(target)
            self.assertNotEqual(skill.read_bytes(), old)
            skill.write_text("user change", encoding="utf-8")
            with self.assertRaises(FileExistsError):
                install(target)
            self.assertEqual(skill.read_text(encoding="utf-8"), "user change")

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
