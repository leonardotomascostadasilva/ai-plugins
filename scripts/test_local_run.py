import sys
import tempfile
import unittest
from pathlib import Path
sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "plugins/engineering/scripts"))
from local_run import init, change, location, read

class LocalTests(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.root = Path(self.tmp.name)
        spec = self.root / "draft.md"
        spec.write_text("Fix increment; test returns 42.")
        self.run = location(self.root, "counter")
        init(self.run, spec)
        self.plan = [{"id":"a","scope":"fix","criteria":["test passes"]},{"id":"b","scope":"integration","criteria":["build passes"],"depends_on":["a"]}]

    def approve(self):
        change(self.run, "approve", confirm=True)
        change(self.run, "plan", plan=self.plan)

    def test_no_approval(self):
        with self.assertRaises(ValueError):
            change(self.run, "plan", plan=self.plan)

    def test_resume_and_dependencies(self):
        self.approve()
        change(self.run, "claim")
        with self.assertRaises(ValueError):
            change(self.run, "claim")
        change(self.run, "pass", task="a", attempt=0, evidence="test")
        s = change(self.run, "claim")
        self.assertEqual(s["tasks"][1]["status"], "running")
        change(self.run, "pass", task="b", attempt=0, evidence="build")
        change(self.run, "candidate", candidate="diff1")
        change(self.run, "review", candidate="diff1", evidence="review")
        with self.assertRaises(ValueError):
            change(self.run, "verification", candidate="diff2", evidence="test")
        s = change(self.run, "verification", candidate="diff1", evidence="test")
        self.assertEqual(s["verification"], "test")

    def test_retry_limit_and_stale_attempt(self):
        self.approve()
        for n in range(3):
            change(self.run, "claim")
            with self.assertRaises(ValueError):
                change(self.run, "pass", task="a", attempt=n+1, evidence="stale")
            change(self.run, "fail", task="a", attempt=n, evidence="failure")
        self.assertEqual(read(self.run/"state.json")["tasks"][0]["status"], "blocked")
        with self.assertRaises(ValueError):
            change(self.run, "claim")

    def test_changed_spec(self):
        self.approve()
        (self.run/"spec.md").write_text("different scope")
        with self.assertRaises(ValueError):
            change(self.run, "claim")

    def test_final_repair_reopens_dependents(self):
        self.approve()
        for key in ("a", "b"):
            change(self.run, "claim")
            change(self.run, "pass", task=key, attempt=0, evidence="test")
        change(self.run, "candidate", candidate="diff1")
        change(self.run, "review", candidate="diff1", evidence="review")
        s = change(self.run, "repair", task="a", candidate="diff1", evidence="integration failure")
        self.assertEqual([t["status"] for t in s["tasks"]], ["pending", "pending"])
        self.assertIsNone(s["review"])
        self.assertEqual(s["repairs"], 1)
        with self.assertRaises(ValueError):
            change(self.run, "verification", candidate="diff1", evidence="stale")

    def test_empty_candidate(self):
        self.approve()
        for key in ("a", "b"):
            change(self.run, "claim")
            change(self.run, "pass", task=key, attempt=0, evidence="test")
        with self.assertRaises(ValueError):
            change(self.run, "candidate", candidate="")
