"""Run only inside the managed runtime. Exit status is the only output."""
import http.client
import json
import subprocess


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
            and body == {"protocol": 1, "extension": "0.1.0", "operations": []})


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
                     body=json.dumps({"protocol": version}), headers=headers)
        response = conn.getresponse()
        if response.status != 200:
            return response.status, None
        body = response.read(4097)
        if len(body) > 4096:
            return 200, None
        return 200, json.loads(body)
    finally:
        conn.close()


if __name__ == "__main__":
    try:
        passed = runtime_matches() and qualify(native_call)
    except Exception:
        raise SystemExit(1)
    raise SystemExit(0 if passed else 2)
