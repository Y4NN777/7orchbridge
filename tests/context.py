import asyncio
import runpy
import sys
import types
import unittest
from unittest.mock import patch
from pathlib import Path
from threading import Lock


class ContextTest(unittest.TestCase):
    def test_bind_once_and_observe(self):
        contexts = {}
        saved = set()

        class Context:
            get = staticmethod(contexts.get)

            def __init__(self, config, id):
                self.id = id
                self.data = {}
                contexts[id] = self

            def get_data(self, key):
                return self.data.get(key)

            def set_data(self, key, value):
                self.data[key] = value

        persist = types.SimpleNamespace(saved_chat_ids=lambda: saved,
                                        save_tmp_chat=lambda c: saved.add(c.id))
        modules = {"helpers.api": types.SimpleNamespace(ApiHandler=object),
                   "helpers": types.SimpleNamespace(persist_chat=persist),
                   "agent": types.SimpleNamespace(AgentContext=Context),
                   "initialize": types.SimpleNamespace(initialize_agent=lambda: {})}
        with patch.dict(sys.modules, modules):
            path = Path(__file__).resolve().parents[1] / "assets/native/agentzero/api/handshake.py"
            handler = runpy.run_path(str(path))["Handshake"]()
            handler.thread_lock = Lock()
            req = types.SimpleNamespace(headers={"X-API-KEY": "fixture"})
            identity = {"protocol": 1, "session": "a"*32, "binding": "b"*64,
                        "expires": 4102444800}

            def call(action, **changes):
                return asyncio.run(handler.process(dict(identity, action=action, **changes), req))

            for bad in ({"expires": 1}, {"protocol": True}, {"session": "../"},
                        {"binding": ""}, {"extra": True}):
                self.assertIn("error", call("bind", **bad))
            self.assertIn("error", call("observe"))
            self.assertFalse(contexts)
            self.assertEqual(call("bind"), identity)
            self.assertEqual(saved, {identity["session"]})
            self.assertEqual(call("observe"), identity)
            self.assertIn("error", call("bind"))
            self.assertIn("error", call("observe", binding="c"*64))
            self.assertIn("error", call("observe", expires=4102444801))
            contexts.clear()
            self.assertIn("error", call("bind"))
            self.assertFalse(contexts)


if __name__ == "__main__":
    unittest.main()
