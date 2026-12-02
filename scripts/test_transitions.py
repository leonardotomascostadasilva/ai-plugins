import unittest
from workflow import digest, validate_history

def snapshot(phase, scope="fix", candidate="diff-A"):
    return dict(phase=phase, scope=scope, criteria=["passes"],
                approval={"scope_hash": digest({"scope": scope, "criteria": ["passes"]}), "reference": "human turn 2"},
                candidate=candidate, review={"candidate": candidate, "status": "PASS", "evidence": "review"},
                verification={"candidate": candidate, "status": "PASS", "evidence": "test"})

class HistoryTests(unittest.TestCase):
    def test_valid(self):
        self.assertEqual(validate_history([snapshot(p) for p in ("alignment", "approved", "planning", "executing", "reviewing", "verifying", "completed")]), [])
    def test_skip_approval(self):
        self.assertTrue(validate_history([snapshot("alignment"), snapshot("executing")]))
    def test_scope_change(self):
        self.assertTrue(validate_history([snapshot("alignment"), snapshot("approved"), snapshot("planning", "other")]))
    def test_changed_candidate(self):
        self.assertTrue(validate_history([snapshot(p) for p in ("alignment", "approved", "planning", "executing", "reviewing")] + [snapshot("verifying", candidate="diff-B")]))
    def test_retry_path(self):
        self.assertEqual(validate_history([snapshot(p) for p in ("alignment", "approved", "planning", "executing", "reviewing", "executing", "reviewing", "verifying", "completed")]), [])
