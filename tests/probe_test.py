import unittest

import sys
from types import ModuleType
from unittest.mock import patch

from probe import qualify, native_call


class Qualification(unittest.TestCase):
    def test_runtime_revision(self):
        from probe import runtime_matches
        with patch("subprocess.check_output") as git:
            git.return_value = "a" * 40
            self.assertFalse(runtime_matches())
            git.return_value = "2b0b3a416d80638379dc575798a4174ab4d3e1d9\n"
            self.assertTrue(runtime_matches())

    def test_rejects_runtime_accepting_invalid_key(self):
        def call(version, authenticated):
            if authenticated is False:
                return 401, None
            if version == 2:
                return 200, {"error": "incompatible"}
            return 200, {"protocol": 1, "extension": "0.4.0", "operations": ["browser.capture"]}
        self.assertFalse(qualify(call))

    def test_pinned_docker_port(self):
        helpers = ModuleType("helpers")
        helpers.runtime = ModuleType("helpers.runtime")
        helpers.runtime.get_web_ui_port = lambda: 5000
        settings = ModuleType("helpers.settings")
        settings.get_settings = lambda: {}
        with patch.dict(sys.modules, {"helpers": helpers, "helpers.settings": settings}), \
                patch("probe.http.client.HTTPConnection") as http:
            http.return_value.getresponse.return_value.status = 401
            self.assertEqual(native_call(1, False), (401, None))
            http.assert_called_once_with("127.0.0.1", 80, timeout=5)

    def test_requires_native_auth_and_matching_protocol(self):
        good = {"protocol": 1, "extension": "0.4.0", "operations": ["browser.capture"]}

        def check(unauth, invalid, valid):
            def call(version, authenticated):
                if authenticated is not True:
                    return unauth, None
                return invalid if version == 2 else valid
            return qualify(call)

        refused = (200, {"error": "incompatible"})
        self.assertTrue(check(401, refused, (200, good)))
        self.assertFalse(check(200, refused, (200, good)))
        self.assertFalse(check(401, (200, good), (200, good)))
        for bad in (dict(good, extension="0.5.0"), dict(good, protocol=True),
                    dict(good, operations=["unreviewed"]), {"error": "unauthorized"}):
            self.assertFalse(check(401, refused, (200, bad)))
        self.assertFalse(check(401, refused, (401, good)))


if __name__ == "__main__":
    unittest.main()
