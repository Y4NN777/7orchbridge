import unittest

from probe import qualify


class Qualification(unittest.TestCase):
    def test_requires_native_auth_and_matching_protocol(self):
        good = {"protocol": 1, "extension": "0.1.0", "operations": []}

        def check(unauth, invalid, valid):
            def call(version, authenticated):
                if not authenticated:
                    return unauth, None
                return invalid if version == 2 else valid
            return qualify(call)

        refused = (200, {"error": "incompatible"})
        self.assertTrue(check(401, refused, (200, good)))
        self.assertFalse(check(200, refused, (200, good)))
        self.assertFalse(check(401, (200, good), (200, good)))
        for bad in (dict(good, extension="0.2.0"), dict(good, protocol=True),
                    dict(good, operations=["unreviewed"]), {"error": "unauthorized"}):
            self.assertFalse(check(401, refused, (200, bad)))
        self.assertFalse(check(401, refused, (401, good)))


if __name__ == "__main__":
    unittest.main()
