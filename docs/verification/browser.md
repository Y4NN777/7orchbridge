# Mode B • Native browser capture, 29 December 2026

## Scope

The 0.3.0 plugin advertises one protocol 1 operation, `browser.capture`. The dedicated Linux amd64 fixture uses the [pinned release](../../assets/configs/release.json), no external networking, no published ports and the [offline vocabulary](native-context.md). The paired prior plugin for upgrade or rollback is 0.2.0. Migration from 0.1.0 requires the earlier 0.2.0 controller first.

The only input is a label of 1 to 64 ASCII letters, digits, underscores or hyphens. The native handler constructs an inline document from the label. There is no URL, script, selector, host path or runtime method supplied by a worker. The handler requires a matching context, an unexpired deadline and a one-use local ticket for this exact request. The API key stays in Agent Zero. This assumes a trusted runtime filesystem and administrator account. Do not grant untrusted code access to the runtime account, Docker or the private service directory.

The plugin uses the original browser runtime for open, state inspection, JPEG screenshot and tab closure. The page carries its title and 32 black or white cells encoding the first four SHA-256 bytes of the label. Go checks the marker pixels, limits dimensions and stores the JPEG by full content digest under `~/.local/state/7orchbridge/artifacts`. The marker is a fixture check. It does not authenticate an arbitrary document.

## Reproduce on a dedicated instance

```sh
make check
make build
export IMAGE=$(jq -r .image assets/configs/release.json)
tests/browser.sh
```

The CLI accepts `session-capture SCOPE OPERATION LABEL DEADLINE` where SCOPE follows the [session procedure](native-context.md). Specify an absolute Unix deadline within the grant. The grant triple is `B browser.capture sha256:HEX`. Hash the exact UTF-8 JSON bytes `{"label":"example"}` without a newline, replacing example with the requested label. Only the operation listed in discovery is executable.

The v3 journal records a single-use scope and dispatch intent in the same transaction. A caller repeating the identical request receives the recorded status and a verified artifact when available. A repeated ID with changed inputs conflicts. Check the state explicitly. An interrupted dispatch can remain dispatching or unknown. The bridge does not infer success or redispatch. Cancellation and reconciliation of all uncertain effects remain open.

## Evidence and limits

The missing operation and capture fixtures failed before the corresponding implementations. Commits `1e9f4ac`, `91f3acd`, `e3048de`, `135e0cb` and `ca8e6ae` cover the ledger, plugin, transport, artifact checks and CLI. On the live instance the first JPEG measured 1024 × 768, 14,485 bytes, SHA-256 `a254e569297933a174a49a6523d622effe820d01f7555acfb98cce5341a08ccb`. The label was visually inspected. The archived tree at `b67a4c4` passed again with a fresh label and a 14,588-byte image. Both tests denied a changed input, verified the file checksum, returned the same receipt on replay and revoked the grant.

The browser code invokes no reasoning model. The network-disabled runtime logged blocked requests for embedding resources during the session experiment. No billable provider connection was enabled. Local model calls were not independently instrumented. External navigation, mode A and the mixed mission remain unqualified. Development and verification used AI assistance.

## Local service and SDK

At `50112f8` the archived package passed the real [SDK fixture](../../sdk/go/native_test.go) in 23.74 seconds. It bound a context, refused another session ID, delivered the JPEG and matching revision, returned identical bytes on replay and refused artifact access after withdrawal. SQLite showed three completed capture operations across the CLI and SDK trials, with all three grants revoked.

```sh
GENERATION=$(bin/7orchbridge inspect qualification "$IMAGE" | jq -er .generation)
ORCHBRIDGE_TEST_GENERATION="$GENERATION" go test -race -count=1 -v ./sdk/go
```

The [private session service](native-context.md) also accepts POST `/v1/operations`. Use `Client.Capture(ctx, session, operationID, label, deadline)` on its private socket. The SDK checks the returned input digest, session and operation, byte count, MIME, SHA-256 and JPEG header. The caller must compare the recorded revision to its current mission and independently check the content before accepting a result. The CLI and service require the Docker CLI for the bounded capture stream.

## Reading the operation journal

The CLI command `session-events SCOPE AFTER LIMIT` and the private GET
route `/v1/events?after=0&limit=10` read committed events for the current
grant only. Use `client.Events(ctx, session.ID, cursor, limit)` from Go.
Start at zero and use the returned cursor on each new request. Limits
range from 1 to 100. Each event contains the operation ID, sequence,
state and UTC recording time. No payload, diagnostic log or image appears
in the event page.

Sequence numbers are global. A numeric gap can belong to a different
grant. If a nonzero cursor is absent or belongs to another session,
the service returns conflict. A caller may explicitly resynchronize
from zero. The service never rewinds automatically. An expired or
revoked grant cannot read the journal. Reads do not take the instance
mutation lock, so dispatch intent can be observed during execution.

The live test at `58a3c0c` resumed after the first dispatch event from a
second SDK client. It matched the completion to the same operation,
refused a nonexistent cursor and denied the page after withdrawal.
The test used a real offline browser and a private socket. Whole-process
failure during browser execution was not simulated by this check.

## Orchestrator pairing

The 7codagents-orch adapter at `4acdb4a` connected to bridge `bccbd0a`
and independently checked the JPEG marker and digest. The optional
MCP build at `b72f586` exercised the same path through a Bubblewrap
relay. The 12,200-byte image had SHA-256
`5df68451478919759e6701c8306c4d9c9272338720ecbee30a350d27d3596f29`.
The fixture used a synthetic client identity, no coding-agent process.
See the orchestrator's `docs/CLI.md` for the paired local build.

## Operation control

The 0.4.0 plugin pairs with 0.3.0 for offline upgrade and rollback. The
SQLite v4 migration adds an index and a view over the original journal.
The latest event determines the public state. Read the view
`operation_status` for diagnostics because the older `operations.state`
column groups confirmed cancellation with failed execution.

Run `make check build` and then
`ORCHBRIDGE_TEST_GENERATION="$GENERATION" go test -race -count=1 -v ./sdk/go`
on the dedicated offline fixture. The test kills only its own disposable
capture CLI after the dispatch event commits. A crash at this point does
not prove whether Chromium had already opened the page.

The operator commands take the same seven scope arguments as
`serve-session`, followed by the session ID and operation ID.

```sh
bin/7orchbridge session-status "${scope[@]}" "$session" "$operation"
bin/7orchbridge session-cancel "${scope[@]}" "$session" "$operation"
```

The SDK exposes `Status(ctx, session, operation)` and
`Cancel(ctx, session, operation)`. The private socket accepts GET on
`/v1/operations/{id}` and POST on `/v1/operations/{id}/cancel` with the
`X-Bridge-Session` header. The server also checks the live grant, subject
and generation binding. Read `Events` after reconnecting.

- A cancellation request commits once. The controller writes a scoped
  marker inside the pinned instance. The plugin checks before browser
  startup and between native calls. A running call can finish first.
- Only a matching native receipt after cleanup yields `cancelled`.
  Losing transport or exceeding a deadline cannot establish termination.
  A late marker can remain in the container temporary directory. Operation
  IDs cannot be reused.
- A status lookup after controller loss checks the instance lock before
  recording `unknown`. A concurrent mutation can defer recovery until the
  next lookup. No operation is launched by status or cancellation.

On 29 December 2026, revision `c639429` passed the staged archive checks
and the native SDK test in 43.86 seconds on generation
`01532eee93a80393ae69c1294479bcd44e04b705c0d9641378c5d822a7427d86`.
The test checked a completed screenshot, explicit cancellation, duplicate
cancellation, controller loss and client disconnection. An independent
client observed native cancellation after disconnection. No language
model or coding agent was invoked.
