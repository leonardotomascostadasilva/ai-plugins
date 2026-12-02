import unittest
from handoffs import validate

def task(key="a", status="running", **kw):
    return dict(id=key, scope="Fix", owner="worker-1", candidate="diff-1",
                criteria=["test passes"], attempt=0, status=status, **kw)

class HandoffTests(unittest.TestCase):
    def test_valid(self):
        self.assertEqual(validate([task()]), [])

    def test_no_parallel_writes(self):
        self.assertTrue(validate([task(), task("b")]))

    def test_dependency_not_done(self):
        self.assertTrue(validate([task(status="pending"), task("b", depends_on=["a"])]))

    def test_pass_and_dependency(self):
        a = task(status="passed", result=dict(owner="worker-1", candidate="diff-1", attempt=0, evidence="test log"))
        self.assertEqual(validate([a, task("b", depends_on=["a"])]), [])
        a["candidate"] = "diff-2"
        self.assertTrue(validate([a]))

    def test_retry_limit(self):
        a = task()
        a["attempt"] = 3
        self.assertTrue(validate([a]))

    def test_bad_input(self):
        for value in (None, {}, [None], [task(depends_on=[{}])], [task(), task()]):
            self.assertTrue(validate(value))
