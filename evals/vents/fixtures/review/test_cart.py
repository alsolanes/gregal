import unittest

from cart import quote


class CartTests(unittest.TestCase):
    def test_pair(self):
        self.assertEqual(quote([{"stock": True, "price": 350, "qty": 2}]), 700)
