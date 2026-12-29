# Native context qualification • 29 December 2026

## Boundary

The 0.2.0 extension uses the [I1 image and runtime](I1.md). Its private handler can create a blank AgentContext and observe an existing one. It calls native persistence and stores an attribution digest and expiry in context data. Grant IDs cannot be reused. The session identity is chosen before dispatch and committed with a reservation. The controller checks the live assignment and grant again after authenticated readback. The binding digest is correlation data. Authorization depends on the grant and the trusted controller boundary.

An unknown reply leaves the reservation unresolved. Use `session-check` with the same scope. Only a matching native observation can confirm it. Opening again conflicts. A withdrawn grant leaves the chat and its audit history intact. Revocation prevents further access through the bridge. An administrator with Docker access or direct native credentials is outside that boundary.

## Offline setup

Provision the pinned image as described in the README. To migrate a dedicated 0.1.0 fixture, inspect and review the generation, stop it and run `bin/7orchbridge upgrade-plugin qualification "$IMAGE" "$GENERATION"`. Start and run doctor. The reverse command is `rollback-plugin` on a stopped 0.2.0 installation. Use the matching prior binary afterward. Both directions require the exact source files and verify the written archive. This switches only plugin code. It does not migrate user data or restore snapshots.

The pinned tokenizer uses the public [cl100k vocabulary](https://openaipublic.blob.core.windows.net/encodings/cl100k_base.tiktoken). Fetch this asset on the host. The cache script checks the hash pinned by the installed tiktoken implementation on both sides. The runtime stays offline. Reapply after container replacement or cache cleanup.

```sh
export IMAGE=$(jq -r .image assets/configs/release.json)
export TOKENIZER=/absolute/path/to/cl100k_base.tiktoken
make build
scripts/cache-tokenizer.sh
tests/session.sh
```

Run only on the dedicated idle fixture. This creates an empty chat and restarts the container once. The test does not delegate a message or navigate a browser.

## Recorded results

- The initial 0.1.0 handler returned incompatible on bind. Version 0.2.0 in `9bcaa9e` rejected mismatched, expired and duplicate contexts in fixtures. The actual stopped fixture was upgraded using `6392676`. Live reverse migration was not exercised.
- The embedded observer in `929b587` requires matching bind and read receipts. The controller in `2c24e2a` recovered a lost reply in tests with one native dispatch. The local commands in `77ea610` check generation and assignment.
- A first native reservation returned unknown during offline initialization. The stack pointed to tiktoken and the absent vocabulary. The corresponding grant was revoked and its reservation remained unconfirmed.
- After verified cache provisioning, `445ae81` passed the real context journey. Duplicate open and a different agent were rejected. An authenticated observation after restart returned the same receipt. A further read was refused after revocation. SQLite retained the issued, reserved, bound and revoked events.

No paid model call was requested. No active model session, browser operation, independent artifact verification or multi-tenant isolation is established by these checks. Development and qualification used AI assistance.

## SDK and administrator commands

The CLI uses the private state directory described in [I2](I2.md). In these commands SCOPE denotes the positional arguments `INSTANCE GENERATION GRANT AGENT ASSIGNMENT MISSION REVISION`. Only the administrative account issues grants and chooses the subject. Use a unique grant and a future expiry in Unix seconds. Supply exact input digests as sha256-prefixed lowercase hex.

- `session-issue SCOPE EXPIRY MODE CAPABILITY DIGEST` accepts up to 32 explicit triples. A stored scope is not an advertised capability.
- `session-open SCOPE`, `session-check SCOPE` and `session-revoke SCOPE` control the reservation.
- `serve-session SCOPE` prints a startup record containing the socket path. Only the trusted orchestrator should receive that path. Stop with SIGTERM. Isolate agent processes from the controller account and its filesystem. File permissions alone cannot isolate processes running as the same user.
- The [Go SDK](../../sdk/go/client.go) accepts the socket path via `bridge.New`. Call `Open(ctx)` once or `Observe(ctx)` for read-only reconciliation. The server accepts an empty POST to `/v1/sessions` or GET to `/v1/sessions/current`. The caller cannot select an agent in either request.

On the archived tree of `9ef9307`, `make check` and the following dedicated test passed. A separate controller process exercised the actual runtime via the SDK, rejected a duplicate and denied observation after grant withdrawal. No orchestrator binary was used in this test.

```sh
make build
ORCHBRIDGE_TEST_GENERATION="$GENERATION" go test -race -count=1 -v ./sdk/go
```
