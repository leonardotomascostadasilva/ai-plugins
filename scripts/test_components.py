import unittest
import tempfile
import shutil
from pathlib import Path
from validate_components import ROOT, budget_errors, validate

class ComponentTests(unittest.TestCase):
    def test_repository(self):
        self.assertEqual(validate(ROOT), [])

    def test_role_drift(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            for folder in ("plugins", "adapters"):
                shutil.copytree(ROOT / folder, root / folder)
            role = root / "adapters/codex/agents/explorer.toml"
            role.write_text('sandbox_mode = "read-only"\ndeveloper_instructions = "Different job."\n')
            self.assertIn("Role instruction drift: explorer", validate(root))

    def test_word_budget(self):
        self.assertTrue(budget_errors("a " * 91, 90, 800))

    def test_character_budget(self):
        self.assertTrue(budget_errors("a" * 801, 90, 800))

    def test_small_component(self):
        self.assertEqual(budget_errors("Return evidence.", 90, 800), [])

if __name__ == "__main__":
    unittest.main()
