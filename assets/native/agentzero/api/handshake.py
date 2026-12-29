"""Private discovery and context management. Agent Zero verifies the API key before dispatch."""
import asyncio
import base64
import hashlib
import json
import os
import stat
import re
import time

from helpers.api import ApiHandler


class Handshake(ApiHandler):
    @classmethod
    def requires_loopback(cls):
        return True

    @classmethod
    def requires_api_key(cls):
        return True

    @classmethod
    def requires_auth(cls):
        # Machine API, no web session. Keep native API key checks enabled.
        return False

    async def process(self, input, request):
        if not request.headers.get("X-API-KEY"):
            return {"error": "unauthorized"}
        if isinstance(input, dict) and "action" in input:
            if input["action"] == "browser.capture":
                return await self.capture(input)
            return self.context_request(input)
        if input != {"protocol": 1} or type(input["protocol"]) is not int:
            return {"error": "incompatible"}
        return {"protocol": 1, "extension": "0.4.0", "operations": ["browser.capture"]}

    def context_request(self, payload):
        if (set(payload) != {"protocol", "action", "session", "binding", "expires"}
                or type(payload["protocol"]) is not int or payload["protocol"] != 1
                or payload["action"] not in ("bind", "observe")
                or type(payload["expires"]) is not int
                or payload["expires"] <= time.time()
                or not isinstance(payload["session"], str)
                or not re.fullmatch("[a-f0-9]{32}", payload["session"])
                or not isinstance(payload["binding"], str)
                or not re.fullmatch("[a-f0-9]{64}", payload["binding"])):
            return {"error": "unauthorized"}

        from agent import AgentContext
        from helpers import persist_chat
        from initialize import initialize_agent

        identity = dict(payload)
        action = identity.pop("action")
        session = identity["session"]
        key = "orchbridge_binding_v1"
        with self.thread_lock:
            existing = AgentContext.get(session)
            if action == "bind":
                if existing is not None or session in persist_chat.saved_chat_ids():
                    return {"error": "conflict"}
                if identity["expires"] <= time.time():
                    return {"error": "unauthorized"}
                existing = AgentContext(config=initialize_agent(), id=session)
                existing.set_data(key, identity)
                persist_chat.save_tmp_chat(existing)
            if (existing is None or existing.get_data(key) != identity
                    or identity["expires"] <= time.time()
                    or session not in persist_chat.saved_chat_ids()):
                return {"error": "unauthorized"}
            return identity

    @staticmethod
    def consume_ticket(payload):
        # The privileged probe stages one exact request. A native API key
        # alone cannot authorize an operation. Never accept a supplied path.
        ticket = payload["ticket"]
        if not isinstance(ticket, str) or not re.fullmatch("[a-f0-9]{64}", ticket):
            return False
        path = "/tmp/orchbridge-" + ticket
        try:
            fd = os.open(path, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK)
            with os.fdopen(fd, "rb") as handle:
                info = os.fstat(fd)
                if (not stat.S_ISREG(info.st_mode) or info.st_uid != os.geteuid()
                        or info.st_mode & 0o077 or info.st_nlink != 1):
                    return False
                raw = handle.read(4097)
                if raw != json.dumps(payload, sort_keys=True).encode():
                    return False
                os.unlink(path)
                return True
        except OSError:
            return False

    @staticmethod
    def cancel_requested(payload):
        key = (payload["session"] + ":" + payload["operation"]).encode()
        path = "/tmp/orchbridge-cancel-" + hashlib.sha256(key).hexdigest()
        try:
            info = os.lstat(path)
            if (not stat.S_ISREG(info.st_mode) or info.st_uid != os.geteuid()
                    or info.st_mode & 0o077 or info.st_nlink != 1):
                raise ValueError("invalid marker")
            os.unlink(path)
            return True
        except FileNotFoundError:
            return False

    async def capture(self, payload):
        identity = {"session", "binding", "protocol", "expires"}
        denied = {"error": "unauthorized"}
        if (set(payload) != identity | {"action", "operation", "deadline", "ticket", "label"}
                or type(payload["deadline"]) is not int or type(payload["expires"]) is not int
                or not time.time() < payload["deadline"] <= payload["expires"]
                or not isinstance(payload["label"], str)
                or not re.fullmatch("[A-Za-z0-9_-]{1,64}", payload["label"])
                or not isinstance(payload["operation"], str)
                or not re.fullmatch("[A-Za-z0-9][A-Za-z0-9._-]{0,127}", payload["operation"])):
            return denied
        expected = {k: payload[k] for k in identity}
        if (not self.consume_ticket(payload)
                or self.context_request(dict(expected, action="observe")) != expected):
            return denied
        from plugins._browser.helpers.runtime import get_runtime

        label = payload["label"]
        # A deterministic visual marker lets the controller check actual pixels.
        bits = hashlib.sha256(label.encode()).digest()[:4]
        cells = "".join('<i style="background:%s"></i>' % ("white" if b & (128 >> n) else "black")
                        for b in bits for n in range(8))
        page = (f"<!doctype html><title>{label}</title><style>body{{margin:0}}"
                "i{display:inline-block;width:16px;height:32px}</style>"
                f"<div>{cells}</div><h1>{label}</h1>")
        url = "data:text/html;base64," + base64.b64encode(page.encode()).decode()
        async with asyncio.timeout_at(asyncio.get_running_loop().time()
                                      + payload["deadline"] - time.time()):
            cancelled = dict(expected, operation=payload["operation"], label=label, cancelled=True)
            if self.cancel_requested(payload):
                return cancelled
            runtime = await get_runtime(expected["session"])
            opened = await runtime.call("open", url)
            tab = opened["id"]
            try:
                if self.cancel_requested(payload):
                    return cancelled
                state = await runtime.call("state", tab)
                if (state.get("context_id") != expected["session"]
                        or state.get("title") != label or state.get("id") != tab):
                    return denied
                if self.cancel_requested(payload):
                    return cancelled
                shot = await runtime.call("screenshot", tab, quality=90)
                if (shot["browser_id"] != tab or shot["mime"] != "image/jpeg"
                        or shot["state"] != state or len(shot["image"]) > 1400000):
                    return denied
                if self.cancel_requested(payload):
                    return cancelled
                return dict(expected, operation=payload["operation"], label=label,
                            image=shot["image"], mime=shot["mime"])
            finally:
                await runtime.call("close_browser", tab)
