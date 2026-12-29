#!/usr/bin/env bash
# Dedicated idle instance only. Two restarts and two journaled changes.
set -euo pipefail
cd "$(dirname "$0")/.."
: "${IMAGE:?set IMAGE to the pinned release}"
id=${INSTANCE:-qualification}
generation=$(bin/7orchbridge inspect "$id" "$IMAGE" | jq -er 'select(.running) | .generation')
[[ $generation =~ ^[a-f0-9]{64}$ ]]
setting() { bin/7orchbridge project-inheritance "$id" "$generation" "$@"; }
initial=$(setting)
revision=$(jq -er 'select(.pending==false and .drift==false) | .revision' <<<"$initial")
original=$(jq -r '.persisted_chat_inherit_project' <<<"$initial")
case "$original" in
  true) target=false ;;
  false) target=true ;;
  *) exit 1 ;;
esac
verify() {
  jq -e --argjson value "$1" --argjson rev "$2" --arg gen "$generation" '
    .version==1 and .generation==$gen and .revision==$rev and
    .desired_chat_inherit_project==$value and .persisted_chat_inherit_project==$value and
    .pending==false and .drift==false' >/dev/null
}
for value in "$target" "$original"; do
  next=$((revision+1))
  setting "$revision" "$value" | verify "$value" "$next"
  echo "Verified stored revision $next ($value)"
  if result=$(setting "$revision" "$value" 2>&1); then exit 1; fi
  jq -e '.error=="conflict"' <<<"$result" >/dev/null
  bin/7orchbridge restart "$id" "$IMAGE" "$generation" |
    jq -e --arg gen "$generation" '.running and .generation==$gen' >/dev/null
  for attempt in {1..30}; do
    if docker --host unix:///var/run/docker.sock exec "$generation" curl -fs --max-time 3 -o /dev/null http://127.0.0.1:80/; then
      break
    fi
    sleep 5
  done
  setting | verify "$value" "$next"
  echo "Verified authenticated readback after restart at revision $next ($value)"
  revision=$next
done
