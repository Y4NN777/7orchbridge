#!/usr/bin/env bash
# Run against a dedicated, idle fixture only. Restart interrupts active work.
set -euo pipefail
cd "$(dirname "$0")/.."
: "${IMAGE:?set IMAGE to the pinned Agent Zero image}"
export INSTANCE=${INSTANCE:-qualification}
tests/qualification.sh
generation=$(bin/7orchbridge inspect "$INSTANCE" "$IMAGE" | jq -er 'select(.running) | .generation')
[[ $generation =~ ^[a-f0-9]{64}$ ]]
engine() { docker --host unix:///var/run/docker.sock "$@"; }
volume() {
  engine inspect --format '{{json .Mounts}}' "$generation" |
    jq -er '.[] | select(.Type == "volume" and .Destination == "/a0/usr") | .Name'
}
fingerprint() {
  engine exec "$generation" sha256sum /a0/usr/plugins/orchbridge/{plugin.yaml,api/handshake.py}
}
before=$(volume)
files=$(fingerprint)
[[ -n $before && -n $files ]]
bin/7orchbridge restart "$INSTANCE" "$IMAGE" "$generation" |
  jq -e --arg id "$generation" '.generation == $id and .running' >/dev/null
[[ $(volume) == "$before" && $(fingerprint) == "$files" ]]
for attempt in {1..12}; do
  if tests/qualification.sh; then
    printf 'Volume, plugin and authenticated discovery verified after restart of %s\n' "$generation"
    exit 0
  fi
  sleep 5
done
exit 1
