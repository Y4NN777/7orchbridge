# Software architecture

Revision 0.2

Implements [SPEC.md](SPEC.md) and [DESIGN.md](DESIGN.md). Source evidence: [RESEARCH.md](RESEARCH.md).

## Architecture and implementation

A modular Go application with ports and adapters manages Agent Zero. A thin Python plugin runs inside the original Agent Zero process and calls native runtime functions. Bash handles installation and small host operations. Use DDD for domain behavior, encapsulation and composition in Go, and contract-first RPC at the process boundary. No FFI, embedded interpreter, mandatory fork, distributed message broker or Kubernetes.

| Component | Implementation | Responsibility |
|---|---|---|
| CLI and service | Go, standard flag/net/http | Administration and execution API; same application services. |
| Runtime manager | Go, Docker Engine API/SDK | Owned containers, pinned images, mounts, limits, health and lifecycle. |
| Reconciler | Go, context, bounded goroutines | Desired/actual state comparison, serialized changes, cancellation. |
| Configuration | Go YAML, native Python settings adapters | Validated revision, native read/apply/readback, secret references. |
| Native bridge | Python, asyncio, Agent Zero plugin mechanism | Typed native operations, native session binding, compatibility handshake. |
| Delegation adapter | Go SDK and in-container HTTP probe | Agent Zero external API and context mapping. The native API key stays inside the network-isolated runtime. |
| Capability gateway | Go HTTP/JSON, Python allowlisted handlers | Direct invocation, grants, resource leases and limits. |
| State | SQLite, pure-Go modernc driver | Durable intent, sessions, operations, instance state and journal. |
| Artifacts | Filesystem, SHA-256 | Bounded streaming, content-addressed storage and manifests. |
| Events | JSON, SSE | Cursor-based event stream; structured slog diagnostics. |
| Contracts | JSON Schema, OpenAPI | Shared wire format, stable errors, Go/Python conformance fixtures. |
| SDK | Go | Typed client for 7codagents-orch; no dependency on Python types. |
| Packaging | Go toolchain, go:embed, Make, Bash, OCI | Single control executable, embedded native assets, pinned runtime. |
| Verification | Go testing, pytest, ShellCheck | Unit, contract, real-runtime and mixed-mode conformance. |

Expose the bridge through the provider adapter in 7codagents-orch. Its agent-facing MCP or native interfaces remain owned by 7codagents-orch; do not require individual agents to call the bridge directly. Use the Go SDK for the system-to-system contract; do not put a second mission controller into the bridge. A2A and ACP are interoperability paths, not required transports for direct native operations. OpenTelemetry export may be added to structured diagnostics when consumed.

## Code boundaries

```text
README.md                 project overview
AGENTS.md                 engineering instructions
Makefile                  build and verification entry point (I1)
go.mod                    Go module (I1)
cmd/7orchbridge/          executable entry point
internal/domain/          identity, states, grants, operation rules
internal/application/     lifecycle, configuration, execution services
internal/runtime/         runtime management port and reconciliation
internal/adapters/docker/ engine implementation
internal/adapters/agentzero/ HTTP client and native bridge adapter
internal/store/           durable state port and SQLite implementation
sdk/go/                   public typed client
assets/                   embed.go and packaged assets
  native/agentzero/       Python plugin source and manifest
  schemas/                canonical wire contracts
  configs/                defaults and release manifest
scripts/                  small Bash operations
tests/                   contract fixtures and runtime conformance
docs/                    PROBLEM, SPEC, DESIGN, ARCHITECTURE, RESEARCH
  verification/           observed evidence per implemented slice
```

Create packages only when consumed by an implemented slice. Domain code does not import Docker, HTTP or Python-specific types. The SDK is a client, not a duplicate controller. Native code is a thin integration layer, not a new Python orchestration system.

## Native integration

Agent Zero distributes a Docker image and loads local plugins from `/a0/usr/plugins/<plugin_name>/`. Install the bridge extension under an upstream-compatible identifier such as `orchbridge` (product name remains 7orchbridge). Use the upstream plugin loading mechanism, without changing core files. Package and pin the plugin with the image digest. The actual plugin endpoint registration and authentication are tested against the pinned distribution before declaring support.

The pinned UI mounts the upstream `api_message` handler at `POST /api/api_message`. Mode A uses that endpoint with `X-API-KEY`, scoped project/profile, message, attachments and context mapping. Retrieve logs/files through the documented external endpoints. `api_terminate_chat` removes chat context; it is not proof of process cancellation. Use verified native termination or report unknown. The upstream MCP server exposes conversation delegation, not all direct tools.

Mode B uses an explicit operation registry in the native plugin. Browser integration calls the original browser runtime (`get_runtime`, `runtime.call`); settings use native settings methods (`get_settings`, `set_settings_delta`); desktop uses the native desktop manager; terminal uses native shell/session helpers. Files, documents, skills, memory and plugins use their respective native owners. Expose typed operations only after conformance; never forward arbitrary method names or import paths. Preserve native async lifecycle and context ownership. No auxiliary model call for deterministic operations; use a disabled model transport test to demonstrate it.

## Interfaces and contracts

Proposed v1 bridge-owned routes (not upstream routes):

| Method/path | Behavior |
|---|---|
| GET /v1/health | Service and dependency readiness. |
| PUT /v1/instances/{id}/desired | Admin-only desired revision, optimistic check. |
| GET /v1/instances/{id} | Desired and observed state. |
| POST /v1/instances/{id}/actions | Explicit administrative lifecycle action. |
| GET /v1/instances/{id}/capabilities | Supported versioned operation descriptors, filtered by authority. |
| POST /v1/sessions | Create a session with validated grant. |
| POST /v1/operations | Submit A or B with caller-generated operation ID. |
| GET /v1/operations/{id} | Query existing operation, including unknown state. |
| POST /v1/operations/{id}/cancel | Request cancellation, not confirmation. |
| GET /v1/events?after=cursor | SSE or bounded event page. |
| GET /v1/artifacts/{id} | Authorized content retrieval. |

Example direct request:

```json
{"version":1,"operation_id":"op-001","session_id":"s-001","mode":"B","capability":"browser.open","input":{"url":"http://fixture:8080"},"deadline":"2026-12-15T22:00:00Z","input_revision":"fixture-rev-1"}
```

Authenticate the 7codagents-orch service/client and validate its scoped grant; session carries attributed agent, assignment, instance generation and grant; do not trust caller-supplied identity fields alone. Return operation ID, state, error category, result and artifact references. Error categories: invalid, unauthorized, unsupported, incompatible, conflict, unavailable, deadline, failed, unknown. Duplicate ID with matching canonical request digest returns existing record; mismatching digest conflicts. Use context cancellation for transport but separately reconcile native effects.

The private native protocol includes handshake, context creation, typed invoke, status, cancellation and artifact retrieval. Use authenticated private HTTP; isolate the network from agent processes where required. Do not assume upstream session IDs are security credentials.

## Persistence and concurrency

SQLite tables: releases, instances, configurations, grants, sessions, leases, operations, events, artifacts. Version migrations; foreign keys, transactions, WAL and explicit durability settings. Persist intent and journal atomically before sending a request. Commit observations and operation state atomically. Use a single controller owner per local state directory and per-instance mutation lock. Bound concurrent operations and event buffers. Native side effects cannot share a database transaction with bridge; reconcile via durable operation identity where available. A lost response before native identity is known remains unknown. No exactly-once guarantee.

## Build and distribution

Go embeds the Python source, configuration, scripts and schemas from directories beneath the embedding package. The Go compiler compiles only Go; Python executes in the Agent Zero interpreter. Validate Python using the compatible runtime environment and test imports there. No local Python installation required for normal use of the packaged controller.

```go
package assets

import "embed"

//go:embed native schemas configs
var Files embed.FS
```

Make targets: build, test, check, integration, package. One check entry point calls formatting, vet, Go tests, Python checks, schema fixtures and shell lint; integration requires a real pinned container. Build Linux amd64 and arm64 with `CGO_ENABLED=0 go build -trimpath` where dependencies support it. Run target-specific integration tests before claiming platform support. Distribution contains binary, checksums, notices and compatibility manifest. Standard installation pulls a pinned OCI image; an offline bundle contains compatible image layers and assets. Offline provisioning does not imply offline model availability.

Install extracts embedded assets into an owned staging directory, validates digests and paths, provisions the image and data volume, installs the extension, starts and checks handshake. Upgrade stages the compatible set and preserves a rollback path for data; never permit uncontrolled upstream self-update to change a pinned managed runtime. Resolve upstream startup/update behavior in the integration test. No privileged container or engine socket mount by default. The host controller's engine access is administrative and must not be exposed to agents.

## Implementation order and verification trace

| Slice | Observable outcome | Requirements |
|---|---|---|
| I1 | Install, start, inspect and stop pinned instance; package binary and extension; verify handshake. | FR01–02, FR06, FR20–22 |
| I2 | Apply and read back configuration; validate grant and session, reject cross-session access. | FR03–05, FR07, FR12, FR18 |
| I3 | Delegate through native API, track durable intent and return correlated response. | FR08, FR13, FR16–17 |
| I4 | Invoke original browser runtime directly with model transport disabled; extend operation catalogue by tested families. | FR09–10, FR12, FR17 |
| I5 | Cancel, restart, reconcile unknown effects and verify upgrade/rollback. | FR14–15, FR18–19 |
| I6 | Integrate the 7codagents-orch provider adapter through the SDK; execute mixed A+B mission and independently verify artifacts. | FR07–12, FR16–17, FR20 |

Both modes are release scope. Each slice includes negative tests and evidence. First complete mixed-mode fixture before claiming integration ready. No test or deployment was performed as part of this document revision.
