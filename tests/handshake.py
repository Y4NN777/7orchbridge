import json
import asyncio
import runpy
import sys
import types
import unittest
from pathlib import Path
from unittest.mock import patch

root = Path(__file__).resolve().parents[1] / "assets"

class HandshakeTest(unittest.TestCase):
    def test_private_discovery(self):
        api = types.ModuleType("helpers.api")
        api.ApiHandler = object
        with patch.dict(sys.modules, {"helpers.api": api}):
            handler = runpy.run_path(str(root / "native/agentzero/api/handshake.py"))["Handshake"]
        self.assertTrue(handler.requires_api_key())
        self.assertTrue(handler.requires_loopback())
        req = types.SimpleNamespace(headers={"X-API-KEY": "fixture"})
        call = lambda payload: asyncio.run(handler().process(payload, req))
        for invalid in ({}, {"protocol": True}, {"protocol": 2}, {"protocol": 1, "operation": "browser"}):
            self.assertEqual(call(invalid), {"error": "incompatible"})
        schema = json.loads((root / "schemas/discovery-v1.json").read_text())
        self.assertEqual(call({"protocol": 1}), schema["const"])
        req.headers.clear()
        self.assertEqual(call({"protocol": 1}), {"error": "unauthorized"})

if __name__ == "__main__":
    unittest.main()
