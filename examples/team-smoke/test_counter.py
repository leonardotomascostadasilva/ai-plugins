import unittest
from counter import next_version

class CounterTests(unittest.TestCase):
    def test_increments_once(self):
        self.assertEqual(next_version(41), 42)

if __name__ == "__main__":
    unittest.main()
