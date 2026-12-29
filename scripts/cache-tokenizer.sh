#!/usr/bin/env bash
# Supply the verified public tokenizer asset to the offline fixture.
set -euo pipefail
cd "$(dirname "$0")/.."
: "${IMAGE:?set IMAGE}" "${TOKENIZER:?absolute path to cl100k_base.tiktoken}"
expected=223921b76ee99bde995b7ff738513eef100fb51d18c93597a113bcffe865b2a7
[[ $TOKENIZER == /* && $(sha256sum <"$TOKENIZER" | cut -d' ' -f1) == "$expected" ]]
generation=$(bin/7orchbridge inspect "${INSTANCE:-qualification}" "$IMAGE" | jq -er 'select(.running) | .generation')
[[ $generation =~ ^[0-9a-f]{64}$ ]]
docker --host unix:///var/run/docker.sock exec -i "$generation" python3 -B -c '
import hashlib, os, pathlib, sys
data = sys.stdin.buffer.read(2**21)
if hashlib.sha256(data).hexdigest() != sys.argv[1]: raise SystemExit(1)
root = pathlib.Path("/tmp/data-gym-cache")
root.mkdir(mode=0o700, exist_ok=True)
if root.is_symlink() or root.stat().st_uid != os.geteuid():
    raise SystemExit(1)
dest = root / "9b5ad71b2ce5302211f9c61530b329a4922fc6a4"
if not dest.exists():
    with dest.open("xb") as out:
        out.write(data)
if dest.is_symlink() or not dest.is_file() or dest.read_bytes() != data:
    raise SystemExit(1)
' "$expected" <"$TOKENIZER"
