import unittest
from workflow import digest, validate

def approved():
    record = {"scope": "Fix version increment", "criteria": ["Increment once"], "phase": "executing"}
    record["approval"] = {"scope_hash": digest({k: record[k] for k in ("scope", "criteria")}), "reference": "human approval turn 2"}
    return record

class WorkflowTests(unittest.TestCase):
    def test_approved(self):
        self.assertEqual(validate(approved()), [])

    def test_unapproved_execution(self):
        r = approved()
        del r["approval"]
        self.assertTrue(validate(r))

    def test_changed_scope_or_criteria(self):
        for key, value in [("scope", "Other task"), ("criteria", ["Other result"])]:
            r = approved()
            r[key] = value
            self.assertTrue(validate(r))

    def test_completed_requires_current_evidence(self):
        r = approved()
        r.update(phase="completed", candidate="diff-A")
        self.assertTrue(validate(r))
        for role in ("review", "verification"):
            r[role] = {"candidate": "diff-A", "status": "PASS", "evidence": "local artifact"}
        self.assertEqual(validate(r), [])
        r["candidate"] = "diff-B"
        self.assertTrue(validate(r))

    def test_malformed(self):
        for r in ([], {}, {"phase": []}, {"phase": "completed", "criteria": [1]}):
            self.assertTrue(validate(r))
