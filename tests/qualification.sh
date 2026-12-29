#!/usr/bin/env bash
# The native key stays in the runtime. Never stream container output to CI.
set -euo pipefail
cd "$(dirname "$0")/.."
: "${IMAGE:?set IMAGE to the pinned Agent Zero image}"
id=${INSTANCE:-qualification}
generation=$(bin/7orchbridge inspect "$id" "$IMAGE" | jq -er 'select(.running == true) | .generation')
[[ $generation =~ ^[0-9a-f]{64}$ ]]
if ! timeout 40 docker --host unix:///var/run/docker.sock exec -i -w /a0 "$generation" /bin/bash -c \
  'source /ins/setup_venv.sh && cd /a0 && exec python -B -' <assets/probe.py >/dev/null 2>&1; then
  echo "Native discovery not confirmed" >&2
  exit 1
fi
bin/7orchbridge inspect "$id" "$IMAGE" | jq -e --arg generation "$generation" '.running and .generation == $generation' >/dev/null
printf 'Authenticated discovery passed for %s on %s\n' "$generation" "$IMAGE"
