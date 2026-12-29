#!/usr/bin/env bash
# Idle dedicated runtime only. Create a blank context and restart once.
set -euo pipefail
cd "$(dirname "$0")/.."
: "${IMAGE:?set IMAGE}"
id=${INSTANCE:-qualification}
generation=$(bin/7orchbridge inspect "$id" "$IMAGE" | jq -er 'select(.running) | .generation')
[[ $generation =~ ^[a-f0-9]{64}$ ]]
grant="fixture-$(date +%s%N)"
scope=("$id" "$generation" "$grant" fixture-agent assignment fixture-mission 1)
reject() {
  local category=$1 result
  shift
  if result=$(bin/7orchbridge "$@" 2>&1); then return 1; fi
  jq -e --arg expected "$category" '.error==$expected' <<<"$result" >/dev/null
}
digest=$(printf '{"url":"about:blank"}' | sha256sum | cut -d' ' -f1)
bin/7orchbridge session-issue "${scope[@]}" "$(( $(date +%s) + 900 ))" B browser.open "sha256:$digest"
echo "Issued $grant"
opened=$(bin/7orchbridge session-open "${scope[@]}")
session=$(jq -er 'select(.bound==true) | .session' <<<"$opened")
[[ $session =~ ^[a-f0-9]{32}$ ]]
echo "Confirmed native binding"
reject conflict session-open "${scope[@]}"
reject unauthorized session-check "$id" "$generation" "$grant" other assignment fixture-mission 1
echo "Duplicate creation and cross-agent access denied"
bin/7orchbridge restart "$id" "$IMAGE" "$generation" | jq -e --arg gen "$generation" '.running and .generation==$gen' >/dev/null
for attempt in {1..36}; do
  if docker --host unix:///var/run/docker.sock exec "$generation" curl -fs --max-time 3 -o /dev/null http://127.0.0.1:80/; then
    break
  fi
  sleep 5
done
observed=$(bin/7orchbridge session-check "${scope[@]}")
[[ $observed == "$opened" ]]
echo "Observed identical session after restart"
bin/7orchbridge session-revoke "${scope[@]}"
reject unauthorized session-check "${scope[@]}"
echo "Revocation confirmed"
