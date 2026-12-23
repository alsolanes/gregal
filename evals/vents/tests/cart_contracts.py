"""Independent checks for cart.py. Run only on reviewed code in a disposable environment."""

import argparse
import runpy
import unittest
from copy import deepcopy
from pathlib import Path


class Contracts(unittest.TestCase):
    def test_quote(self):
        for prices in ([], [20], [7, 33, 155]):
            for discount in (0, 4, 1000):
                with self.subTest(prices=prices, discount=discount):
                    rows = [{"stock": False, "qty": 4, "price": 90} for _ in range(2)]
                    rows.extend({"stock": True, "qty": 2, "price": p} for p in prices)
                    original = deepcopy(rows)
                    total = self.cart["quote"](rows, discount)
                    self.assertEqual(total, max(0, 2 * sum(prices) - discount))
                    self.assertEqual(rows, original)

    def test_recent(self):
        values = [5, 1, 2, 8]
        recent = self.cart["recent"]
        self.assertEqual(recent(values), [1, 2, 8])
        for n in range(7):
            self.assertEqual(recent(values, n), values[max(0, len(values) - n) :])
        self.assertEqual(values, [5, 1, 2, 8])

    def test_add_note(self):
        add = self.cart["add_note"]
        first = add("a")
        self.assertEqual(add("b"), ["b"])
        self.assertEqual(first, ["a"])
        notes = []
        self.assertIs(add("c", notes), notes)
        self.assertEqual(notes, ["c"])

    def test_groups(self):
        for keys in ([], ["z", "z"], ["p", "m", "p", "a", "m", "p"]):
            result = self.cart["groups"]([{"sku": k} for k in keys])
            expected = [(k, keys.count(k)) for k in dict.fromkeys(keys)]
            self.assertEqual(list(result.items()), expected)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("project", type=Path)
    parser.add_argument("function", choices=["quote", "recent", "add_note", "groups"])
    args = parser.parse_args()
    Contracts.cart = runpy.run_path(str(args.project / "cart.py"))
    test = Contracts("test_" + args.function)
    raise SystemExit(not unittest.TextTestRunner().run(test).wasSuccessful())
