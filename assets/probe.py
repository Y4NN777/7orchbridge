"""Run only inside the managed runtime. Only a scoped operation may emit bytes."""
import base64
import os
import re
import secrets
import http.client
import json
import subprocess
import sys
import time


def runtime_matches():
    revision = subprocess.check_output(
        ["git", "-C", "/a0", "rev-parse", "HEAD"], text=True, timeout=5)
    return revision.strip() == "2b0b3a416d80638379dc575798a4174ab4d3e1d9"


def qualify(call):
    status, _ = call(1, False)
    if status != 401:
        return False
    if call(1, "invalid")[0] != 401:
        return False
    if call(2, True) != (200, {"error": "incompatible"}):
        return False
    status, body = call(1, True)
    return (status == 200 and isinstance(body, dict)
            and type(body.get("protocol")) is int
            and body == {"protocol": 1, "extension": "0.4.0", "operations": ["browser.capture"]})


def confirm_context(call, payload):
    expected = dict(payload)
    action = expected.pop("action", None)
    if action not in ("bind", "observe"):
        return False
    for step in (("bind", "observe") if action == "bind" else ("observe",)):
        status, result = call(dict(expected, action=step), True)
        if (status != 200 or result != expected or type(result["protocol"]) is not int
                or type(result["expires"]) is not int):
            return False
    return True


def native_call(version, authenticated):
    return _post(version, authenticated, False)


def message_call(payload, authenticated):
    return _post(payload, authenticated, True)


def _post(version, authenticated, delegation):
    from helpers.settings import get_settings

    headers = {"Content-Type": "application/json"}
    if authenticated == "invalid":
        headers["X-API-KEY"] = "invalid-discovery-fixture"
    elif authenticated:
        key = get_settings()["mcp_server_token"]
        if not key:
            raise RuntimeError("unconfigured")
        headers["X-API-KEY"] = key
    # The pinned Docker launcher sets --port=80 on the UI process only.
    capture = isinstance(version, dict) and version.get("action") == "browser.capture"
    limit = 1450000 if capture else (400000 if delegation else 4096)
    conn = http.client.HTTPConnection("127.0.0.1", 80, timeout=40 if capture or delegation else 5)
    try:
        conn.request("POST", "/api/api_message" if delegation else "/api/plugins/orchbridge/handshake",
                     body=json.dumps(version if isinstance(version, dict) else {"protocol": version}), headers=headers)
        response = conn.getresponse()
        if response.status != 200:
            return response.status, None
        body = response.read(limit+1)
        if len(body) > limit:
            return 200, None
        return 200, json.loads(body)
    finally:
        conn.close()


def local_text_routes(config):
    """Classify only the two global text slots. Never return native values."""
    for key in ("chat_model", "utility_model"):
        slot = config.get(key)
        if not isinstance(slot, dict) or slot.get("provider") != "openai":
            return 13
        if not isinstance(slot.get("name"), str) or not slot["name"].strip():
            return 13
        if slot.get("kwargs", {}) != {}:
            return 13
        base = slot.get("api_base")
        if not isinstance(base, str):
            return 13
        match = re.fullmatch(r"http://127[.]0[.]0[.]1:([1-9][0-9]{0,4})/v1/?", base)
        if not match or int(match[1]) > 65535:
            return 13
    return 14


def project_setting(settings, action):
    """Return only the persisted bit, never export the native settings."""
    if action not in ("read", "enable", "disable"):
        return 2
    field = "chat_inherit_project"
    actual = settings.reload_settings().get(field)
    if type(actual) is not bool:
        return 2
    desired = action == "enable"
    if action != "read" and actual != desired:
        settings.set_settings_delta({field: desired}, apply=False)
        actual = settings.reload_settings().get(field)
        if type(actual) is not bool:
            return 2
    return 11 if actual else 10


def delegate_bytes(observe, send, payload):
    identity = {"protocol", "binding", "session", "expires"}
    if (set(payload) != identity | {"action", "message", "operation", "deadline"}
            or payload["action"] != "agent.delegate"
            or type(payload["deadline"]) is not int or type(payload["expires"]) is not int
            or not time.time() < payload["deadline"] <= payload["expires"]
            or not isinstance(payload["message"], str) or not payload["message"].strip()
            or len(payload["message"].encode()) > 4096 or "\x00" in payload["message"]):
        raise ValueError("invalid")
    check = dict({k: payload[k] for k in identity}, action="observe")
    if not confirm_context(observe, check) or time.time() >= payload["deadline"]:
        raise ValueError("unbound")
    status, result = send({"context_id": payload["session"], "message": payload["message"]}, True)
    if (status != 200 or not isinstance(result, dict) or set(result) != {"context_id", "response"}
            or result["context_id"] != payload["session"]
            or not isinstance(result["response"], str) or not result["response"].strip()
            or len(result["response"].encode()) > 65536 or "\x00" in result["response"]
            or not confirm_context(observe, check) or time.time() >= payload["deadline"]):
        raise ValueError("unconfirmed")
    return result["response"].encode()


def capture_bytes(call, payload):
    if payload.get("action") != "browser.capture":
        raise ValueError("invalid")
    body = dict(payload, ticket=secrets.token_hex(32))
    path = "/tmp/orchbridge-" + body["ticket"]
    fd = os.open(path, os.O_CREAT | os.O_EXCL | os.O_WRONLY, 0o600)
    try:
        with os.fdopen(fd, "wb") as out:
            out.write(json.dumps(body, sort_keys=True).encode())
        status, receipt = call(body, True)
        expected = {k: v for k, v in payload.items() if k not in ("action", "deadline")}
        if status != 200 or not isinstance(receipt, dict):
            raise ValueError("unconfirmed")
        if (receipt == dict(expected, cancelled=True) and receipt["cancelled"] is True
                and type(receipt["protocol"]) is int and type(receipt["expires"]) is int):
            return None
        image = receipt.pop("image", None)
        if receipt != dict(expected, mime="image/jpeg") or type(receipt["protocol"]) is not int:
            raise ValueError("unconfirmed")
        return base64.b64decode(image, validate=True)
    finally:
        try:
            os.unlink(path)
        except FileNotFoundError:
            pass


if __name__ == "__main__":
    try:
        capture = sys.argv[1:] == ["capture"]
        delegate = sys.argv[1:] == ["delegate"]
        if capture or delegate:
            output = os.dup(1)
            with open(os.devnull, "wb") as sink:
                os.dup2(sink.fileno(), 1)
        passed = runtime_matches() and qualify(native_call)
        if passed and len(sys.argv) > 1:
            if capture or delegate:
                payload = json.loads(sys.stdin.buffer.read(32768 if delegate else 4096))
                image = (delegate_bytes(native_call, message_call, payload) if delegate
                         else capture_bytes(native_call, payload))
                if image is None:
                    raise SystemExit(42)
                with os.fdopen(output, "wb") as out:
                    out.write(image)
                raise SystemExit(0)
            if len(sys.argv) != 2:
                raise SystemExit(2)
            if sys.argv[1].startswith("{"):
                ok = confirm_context(native_call, json.loads(sys.argv[1]))
                raise SystemExit(12 if ok else 3)
            if sys.argv[1] == "local-text-routes":
                from plugins._model_config.helpers import model_config
                raise SystemExit(local_text_routes(model_config.get_effective_config()))
            from helpers import settings
            raise SystemExit(project_setting(settings, sys.argv[1]))
    except Exception:
        raise SystemExit(1)
    raise SystemExit(0 if passed else 2)
