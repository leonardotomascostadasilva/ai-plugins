import unittest
from validate_components import ROOT, budget_errors, validate

class ComponentTests(unittest.TestCase):
    def test_repository(self):
        self.assertEqual(validate(ROOT), [])

    def test_word_budget(self):
        self.assertTrue(budget_errors("a " * 91, 90, 800))

    def test_character_budget(self):
        self.assertTrue(budget_errors("a" * 801, 90, 800))

    def test_small_component(self):
        self.assertEqual(budget_errors("Return evidence.", 90, 800), [])

if __name__ == "__main__":
    unittest.main()
