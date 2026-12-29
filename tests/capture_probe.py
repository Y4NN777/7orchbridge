import os
import unittest
from probe import capture_bytes


class ProbeTest(unittest.TestCase):
    def test_ticket_and_matching_receipt(self):
        paths = []
        payload = dict(protocol=1, binding="b"*64, session="a"*32, expires=4102444800,
                       deadline=4102444799, label="hello", action="browser.capture", operation="op")

        def call(body, authenticated):
            self.assertTrue(authenticated)
            path = "/tmp/orchbridge-" + body["ticket"]
            paths.append(path)
            self.assertEqual(os.stat(path).st_mode & 0o777, 0o600)
            result = {k: v for k, v in payload.items() if k not in ("action", "deadline")}
            return 200, dict(result, image="YWJj", mime="image/jpeg")

        self.assertEqual(capture_bytes(call, payload), b"abc")
        self.assertFalse(os.path.exists(paths[0]))
        ack = {k: v for k, v in payload.items() if k not in ("action", "deadline")}
        self.assertIsNone(capture_bytes(lambda *_: (200, dict(ack, cancelled=True)), payload))
        for wrong in (dict(ack, cancelled=1), dict(ack, cancelled=True, operation="other")):
            with self.assertRaises(ValueError):
                capture_bytes(lambda *_: (200, wrong), payload)
        with self.assertRaises(ValueError):
            capture_bytes(lambda *_: (200, {"image": "YWJj"}), payload)
        with self.assertRaises(ValueError):
            capture_bytes(call, dict(payload, action="other"))


if __name__ == "__main__":
    unittest.main()
