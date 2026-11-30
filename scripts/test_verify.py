import sys
import tempfile
import unittest
from verify import run_checks

class VerifyTests(unittest.TestCase):
    def test_pass_fail_blocked(self):
        with tempfile.TemporaryDirectory() as cwd:
            checks = [{"name": "pass", "argv": [sys.executable, "-c", "print('ok')"]},
                      {"name": "fail", "argv": [sys.executable, "-c", "raise SystemExit(3)"]},
                      {"name": "missing", "argv": ["nonexistent-executable-verify-test"]}]
            results = run_checks({"checks": checks}, cwd, 5)
            self.assertEqual([r["status"] for r in results], ["PASS", "FAIL", "BLOCKED"])
            self.assertEqual(results[1]["exit_code"], 3)

    def test_empty_checks_rejected(self):
        with self.assertRaises(ValueError):
            run_checks({"checks": []}, ".", 1)

    def test_timeout(self):
        result = run_checks({"checks": [{"name": "slow", "argv": [sys.executable, "-c", "import time; time.sleep(2)"]}]}, ".", 0.1)
        self.assertEqual(result[0]["status"], "BLOCKED")

if __name__ == "__main__":
    unittest.main()
