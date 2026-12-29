import unittest
from unittest.mock import Mock
from probe import confirm_context


class ContextProbe(unittest.TestCase):
    def test_requires_exact_followup(self):
        request = dict(protocol=1, action="bind", session="a"*32,
                       binding="b"*64, expires=4102444800)
        receipt = request.copy()
        del receipt["action"]
        for wrong in (dict(receipt, session="c"*32), dict(receipt, binding="x"),
                      dict(receipt, protocol=True), dict(receipt, expires=0)):
            call = Mock(side_effect=[(200, receipt), (200, wrong)])
            self.assertFalse(confirm_context(call, request))
            self.assertEqual(call.call_args.args[0]["action"], "observe")
        call = Mock(return_value=(200, receipt))
        self.assertTrue(confirm_context(call, request))
        self.assertEqual(call.call_count, 2)
        call.reset_mock()
        self.assertTrue(confirm_context(call, dict(request, action="observe")))
        self.assertEqual(call.call_count, 1)
        self.assertFalse(confirm_context(call, dict(request, action="other")))


if __name__ == "__main__":
    unittest.main()
