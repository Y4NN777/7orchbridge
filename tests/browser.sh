#!/usr/bin/env bash
# Dedicated offline instance. No navigation to caller-supplied locations.
set -euo pipefail
cd "$(dirname "$0")/.."
: "${IMAGE:?set IMAGE}"
gen=$(bin/7orchbridge inspect qualification "$IMAGE" | jq -er 'select(.running) | .generation')
[[ $gen =~ ^[0-9a-f]{64}$ ]]
grant="capture-$(date +%s%N)"
scope=(qualification "$gen" "$grant" browser-fixture assignment mission 3)
label="Offline-$grant"
digest=$(printf '{"label":"%s"}' "$label" | sha256sum | cut -d' ' -f1)
bin/7orchbridge session-issue "${scope[@]}" "$(( $(date +%s)+300 ))" B browser.capture "sha256:$digest"
trap 'bin/7orchbridge session-revoke "${scope[@]}"' EXIT
bin/7orchbridge session-open "${scope[@]}" | jq -e '.bound' >/dev/null
deadline=$(( $(date +%s)+55 ))
if denied=$(bin/7orchbridge session-capture "${scope[@]}" "$grant" wrong "$deadline" 2>&1); then exit 1; fi
jq -e '.error=="unauthorized"' <<<"$denied" >/dev/null
capture() { bin/7orchbridge session-capture "${scope[@]}" "$grant" "$label" "$deadline"; }
result=$(capture)
echo "$result"
hash=$(jq -er --arg input "sha256:$digest" 'select(.state=="completed" and .mime=="image/jpeg" and .revision==3 and .input_digest==$input) | .digest' <<<"$result")
[[ $hash =~ ^sha256:[0-9a-f]{64}$ ]]
file="$HOME/.local/state/7orchbridge/artifacts/${hash#sha256:}"
[[ $(sha256sum <"$file" | cut -d' ' -f1) == "${hash#sha256:}" ]]
[[ $(capture) == "$result" ]]
echo "Capture, input denial, SHA-256 and duplicate read verified"
