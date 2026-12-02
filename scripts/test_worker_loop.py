import sys
import tempfile
import unittest
from pathlib import Path
from worker_loop import run

def command(code):
    return [sys.executable, "-c", code]

class WorkerLoopTests(unittest.TestCase):
    def test_failure_then_recovery(self):
        with tempfile.TemporaryDirectory() as tmp:
            result = run(tmp, [command("raise SystemExit(1)"), command("print('ok')")])
            self.assertEqual(result["status"], "PASS")
            self.assertEqual([r["exit_code"] for r in result["attempts"]], [1, 0])
            self.assertFalse((Path(tmp) / ".engineering-worker.lock").exists())

    def test_stop_after_three(self):
        with tempfile.TemporaryDirectory() as tmp:
            result = run(tmp, [command("raise SystemExit(1)")] * 3)
            self.assertEqual(result["status"], "FAIL")
            self.assertEqual(len(result["attempts"]), 3)
            with self.assertRaises(ValueError):
                run(tmp, [command("pass")] * 4)

    def test_existing_lock_blocks(self):
        with tempfile.TemporaryDirectory() as tmp:
            lock = Path(tmp) / ".engineering-worker.lock"
            lock.write_text("other owner")
            with self.assertRaises(FileExistsError):
                run(tmp, [command("pass")])
            self.assertEqual(lock.read_text(), "other owner")

    def test_timeout_blocks_repair(self):
        with tempfile.TemporaryDirectory() as tmp:
            result = run(tmp, [command("import time; time.sleep(5)"), command("pass")], 1)
            self.assertEqual(result["status"], "BLOCKED")
            self.assertEqual(result["attempts"], [])
