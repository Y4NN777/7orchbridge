import unittest
from unittest.mock import Mock
from probe import delegate_bytes

class Delegation(unittest.TestCase):
    def test_context_and_observation(self):
        identity = dict(protocol=1, binding="b"*64, session="a"*32, expires=4102444800)
        payload = dict(identity, deadline=4102444799, action="agent.delegate",
                       operation="op", message="Analyse le rapport")
        observe = Mock(return_value=(200, identity))
        reply = dict(context_id=identity["session"], response="Observation")
        send = Mock(return_value=(200, reply))
        self.assertEqual(delegate_bytes(observe, send, payload), b"Observation")
        send.assert_called_once_with(dict(context_id=identity["session"],
                                          message=payload["message"]), True)
        self.assertEqual(observe.call_count, 2)
        for bad in (dict(reply, context_id="other"), dict(reply, response=" "),
                    dict(reply, extra=True), dict(reply, response="a"*65537)):
            with self.assertRaises(ValueError):
                delegate_bytes(observe, Mock(return_value=(200, bad)), payload)
        send.reset_mock()
        for bad in (dict(payload, deadline=1), dict(payload, attachments=[]),
                    dict(payload, message=""), dict(payload, action="browser.capture")):
            with self.assertRaises(ValueError):
                delegate_bytes(observe, send, bad)
        with self.assertRaises(ValueError):
            delegate_bytes(Mock(return_value=(403, None)), send, payload)
        send.assert_not_called()

if __name__ == "__main__":
    unittest.main()
