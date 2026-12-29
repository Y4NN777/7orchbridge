"""Private discovery and context management. Agent Zero verifies the API key before dispatch."""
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
            return self.context_request(input)
        if input != {"protocol": 1} or type(input["protocol"]) is not int:
            return {"error": "incompatible"}
        return {"protocol": 1, "extension": "0.2.0", "operations": []}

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
