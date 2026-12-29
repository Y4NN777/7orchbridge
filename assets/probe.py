"""Run only inside the managed runtime. Exit status is the only output."""
import http.client
import json
import subprocess
import sys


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
            and body == {"protocol": 1, "extension": "0.3.0", "operations": ["browser.capture"]})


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
    conn = http.client.HTTPConnection("127.0.0.1", 80, timeout=5)
    try:
        conn.request("POST", "/api/plugins/orchbridge/handshake",
                     body=json.dumps(version if isinstance(version, dict) else {"protocol": version}), headers=headers)
        response = conn.getresponse()
        if response.status != 200:
            return response.status, None
        body = response.read(4097)
        if len(body) > 4096:
            return 200, None
        return 200, json.loads(body)
    finally:
        conn.close()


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


if __name__ == "__main__":
    try:
        passed = runtime_matches() and qualify(native_call)
        if passed and len(sys.argv) > 1:
            if len(sys.argv) != 2:
                raise SystemExit(2)
            if sys.argv[1].startswith("{"):
                ok = confirm_context(native_call, json.loads(sys.argv[1]))
                raise SystemExit(12 if ok else 3)
            from helpers import settings
            raise SystemExit(project_setting(settings, sys.argv[1]))
    except Exception:
        raise SystemExit(1)
    raise SystemExit(0 if passed else 2)
