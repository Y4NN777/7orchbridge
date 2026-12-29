import asyncio
import runpy
import sys
import types
import unittest
from pathlib import Path
from unittest.mock import AsyncMock, Mock, patch


class CaptureTest(unittest.TestCase):
    def test_only_matching_native_state(self):
        path = Path(__file__).resolve().parents[1] / "assets/native/agentzero/api/handshake.py"
        browser = AsyncMock()
        runtime = types.SimpleNamespace(get_runtime=AsyncMock(return_value=browser))
        modules = {"helpers.api": types.SimpleNamespace(ApiHandler=object),
                   "plugins._browser.helpers.runtime": runtime}
        with patch.dict(sys.modules, modules):
            handler = runpy.run_path(str(path))["Handshake"]()
            req = types.SimpleNamespace(headers={"X-API-KEY": "fixture"})
            identity = dict(protocol=1, session="a"*32, binding="b"*64, expires=4102444800)
            handler.context_request = Mock(side_effect=lambda p: identity if p.get("action")=="observe" else {"error":"invalid"})
            payload = dict(identity, action="browser.capture", operation="op", deadline=4102444799,
                           label="Mission-17", ticket="a"*64)
            call = lambda p: asyncio.run(handler.process(p, req))
            self.assertIn("error", call(payload))
            with patch.object(handler, "consume_ticket", return_value=True):
                for field, value in (("label", "<script>"), ("deadline", 1),
                                     ("url", "file:///"), ("operation", "../")):
                    self.assertIn("error", call(dict(payload, **{field: value})))
                browser.call.assert_not_called()
                state = dict(context_id=identity["session"], title="Mission-17", id=4)
                browser.call.side_effect = [{"id": 4}, state,
                    dict(mime="image/jpeg", image="abc", browser_id=4, state=state), {}]
                self.assertEqual(call(payload)["image"], "abc")
                self.assertEqual([c.args[0] for c in browser.call.call_args_list],
                                 ["open", "state", "screenshot", "close_browser"])
                browser.call.side_effect = [{"id": 4}, dict(state, context_id="other"), {}]
                self.assertIn("error", call(payload))

                with patch.object(handler, "cancel_requested", side_effect=[False, True]):
                    browser.call.side_effect = [{"id": 4}, {}]
                    self.assertIs(call(payload)["cancelled"], True)
                    self.assertEqual(browser.call.call_args.args, ("close_browser", 4))
                with patch.object(handler, "cancel_requested", side_effect=[False, True]):
                    browser.call.side_effect = [{"id": 4}, RuntimeError()]
                    with self.assertRaises(RuntimeError):
                        call(payload)


if __name__ == "__main__":
    unittest.main()
