#!/usr/bin/env bash
# Non-billable preflight only. Never send a user message or create a context.
set -euo pipefail
cd "$(dirname "$0")/.."
image=$(jq -er .image assets/configs/release.json)
gen=${ORCHBRIDGE_TEST_GENERATION:?dedicated fixture generation required}
bin/7orchbridge inspect qualification "$image" | jq -e --arg gen "$gen" '.generation==$gen and .running' >/dev/null
{
 sed '/^if __name__ == "__main__":/,$d' assets/probe.py
 cat <<'PY'
try:
    if not runtime_matches() or not qualify(native_call):
        sys.exit(1)
    if message_call({}, False)[0] != 401 or message_call({}, True)[0] != 400:
        sys.exit(2)
except Exception:
    sys.exit(3)
PY
} | docker --host unix:///var/run/docker.sock exec -i -w /a0 "$gen" /bin/bash -c 'source /ins/setup_venv.sh >/dev/null && cd /a0 && exec python -B -' >/dev/null 2>&1
echo "Authenticated empty message rejected before native delegation"
