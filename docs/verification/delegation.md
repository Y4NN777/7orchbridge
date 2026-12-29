# Mode A · Bounded native messages

The Go adapter uses a private Docker exec channel on the pinned image.
The embedded probe performs HTTP on loopback. The image exposes no
host port and the controller never receives the native API key.
Plugin discovery continues to advertise the direct browser action only.
Message delegation uses the separate upstream external API.

## Operator controls

A delegation requires all of the following.

- Establish the provider and authorize its usage independently. The
  controller has no per-request billing cap on native Agent Zero calls.
- Issue a live grant with mode `A`, capability `agent.delegate` and the
  SHA-256 digest of the compact Go JSON encoding of `{"message":"Review"}`
  for the exact selected message, without a trailing newline.
- Open the scoped session. Only an operator who explicitly appends
  `--enable-delegation` to `serve-session` enables POST on
  `/v1/delegations` and the SDK method `Client.Delegate`. The flag
  applies to this server process. The default socket rejects delegation.
- For direct administration, `session-delegate "${scope[@]}" --enable-delegation`
  accepts the same version 1 request on standard input. Use the seven
  scope arguments from `serve-session`. Supply the bound session ID,
  a unique operation ID and a Unix deadline within the grant.

The following is a request template with deliberately invalid placeholders.

```json
{"version":1,"mode":"A","capability":"agent.delegate","session":"SESSION","operation":"review-1","message":"Review","deadline":0}
```

Messages are limited to 4096 UTF-8 bytes. Native history can retain
message content. Keep secrets out of messages. There are no caller
overrides for model, profile, project, attachments, URLs or paths.
The bridge checks the existing binding before and after the request and
requires the same native context ID. It retains up to 65536 response
bytes as a private text artifact with digest, size and input revision.
Treat the reply as an untrusted observation. Check mission evidence
independently. A timeout cannot prove that model execution stopped.
Do not retry an ambiguous delegation. Status and events refer to the
original operation. The browser cancellation signal does not apply to A.

## Evidence and limits

On 29 December 2026, staged revisions `6b9d0ac` and `ffc986c` passed
`make check`. The application test exercised A and B in one session
with fixture adapters, rejected a changed scope and revoked access,
and retained an ambiguous outcome without a second dispatch.
The SDK test covered opt-in, digest mismatch and malformed observations.

Run `make build` followed by
`ORCHBRIDGE_TEST_GENERATION="$GENERATION" tests/message-auth.sh` against
the dedicated [pinned image](../../assets/configs/release.json) with
plugin 0.4.0. The initial path `/api_message` returned 405.
The installed route `/api/api_message` returned 401 without credentials
and 400 for the authenticated empty object. The pinned handler rejects
the empty message before any context creation or model call.

No model received a message in this qualification. The current network
policy also prevents access to external providers. A configured offline
model or separately approved environment is needed for FR08 and FR11
acceptance. Attachments, scoped project/profile overrides, native file
retrieval and proof of termination for a running model remain open.

## Check the global text routes without sending a message

Build with `make build`. On the owner account, run the following
against the idle offline instance.

```bash
image=$(jq -r .image assets/configs/release.json)
generation=$(bin/7orchbridge inspect qualification "$image" | jq -er 'select(.running) | .generation')
bin/7orchbridge local-text-routes qualification "$generation"
```

The generation-bound probe runs after authenticated discovery. It reads
the global effective preset from the pinned runtime's model configuration
plugin. It returns only a schema version and `global_text_routes_match`.
A match requires both chat and utility slots to have provider `openai`,
a nonempty model name, no extra keyword arguments and an explicit
`http://127.0.0.1:PORT/v1` base, optionally ending in a slash.

This is a configuration diagnostic. It cannot establish reachability,
pricing, embedding or vision settings, per-chat overrides or permission
to delegate. Keep enforcement at the runtime boundary. A false result
does not identify which provider is in use. A probe error gives no
classification.

On 29 December 2026, the staged archive for `9385f9e` passed
`make check build` after the first tests failed on the missing Python
classifier and Go operation. The dedicated instance with plugin 0.4.0
and the image pinned in `assets/configs/release.json` returned
`{"global_text_routes_match":false,"version":1}`. No model request
was made. The matching case was exercised with local fixtures only.
Codex assisted implementation, tests and documentation.

## Mixed session exclusion · FR11

With the store at `5cd046a`, `TestOperationJournal` admitted a delegation
over a capture after reopening SQLite. `TestCancellation` admitted it
while cancellation was still pending. A separate replay of
`TestMixedSessionRace` on that revision returned two fresh intents from
independent connections to the same database.

At `78b760a`, the immediate SQLite transaction checks the session after
handling exact replays. One intent holds the session across modes until
a terminal disposition. An unknown effect keeps the session unavailable.
The losing intent consumes no scope and can proceed after confirmed
completion or cancellation. This guard covers a single bound session.
Sharing native resources between different sessions remains unsupported.

The staged fix passed `make check build` and the dedicated offline
route diagnostic returned false. The concurrency regression uses two
store handles and a start barrier. Reproduce with the following command.

```bash
go test -race -count=10 ./internal/store -run 'TestMixedSessionRace|TestOperationJournal|TestCancellation'
```

These tests need no model. Codex assisted development and verification.
