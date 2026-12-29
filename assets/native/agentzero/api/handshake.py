"""Discovery only. Agent Zero verifies the API key before dispatch."""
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
        if input != {"protocol": 1} or type(input["protocol"]) is not int:
            return {"error": "incompatible"}
        return {"protocol": 1, "extension": "0.1.0", "operations": []}
