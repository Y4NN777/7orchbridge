# Specification

Revision 0.2

Read [PROBLEM.md](PROBLEM.md) for purpose and scope. [DESIGN.md](DESIGN.md) defines the behavior and [ARCHITECTURE.md](ARCHITECTURE.md) maps requirements to implementation slices. Each check describes expected behavior, not an executed test. FR identifiers are stable across documents.

## Actors and use cases

| Actor | Use case | Authority | Requirements |
|---|---|---|---|
| Engineer | Provision, configure, diagnose and upgrade an instance | Administrative access to owned instances | FR01–06, FR18–22 |
| 7codagents-orch | Grant access, create sessions, supervise work and collect results | Scoped grants and assignment identity | FR07, FR11–18, FR20 |
| Agent managed or extended by 7codagents-orch (indirect consumer) | Delegate work (A) or invoke a native capability (B) | Session-bound capability grant | FR08–12, FR17 |
| Agent Zero runtime | Execute native operations and expose observations | Native execution within the granted environment | FR06, FR08–10, FR14–17 |

Both modes are required for the integrated release and must be accessible through the 7codagents-orch provider adapter in both Embedded and Managed operation. Agents are indirect consumers, not independent bridge clients. Administrative operations are not agent capabilities. Product exclusions are defined in PROBLEM.md.

## Functional requirements

| ID | Requirement | Acceptance check |
|---|---|---|
| FR01 | Install a pinned Agent Zero distribution and matching bridge extension; verify artifact identity. | Fresh installation reports matching image digest and extension version; mismatch is rejected. |
| FR02 | Inspect, start, stop, restart and remove owned instances. | Repeated start converges; unrelated containers are untouched; removal preserves data unless explicitly authorized. |
| FR03 | Apply a versioned desired configuration and report actual state and drift. | Change a supported setting, read it back, restart and confirm persistence; invalid settings are rejected. |
| FR04 | Configure native models, providers, projects, profiles, skills and plugins through supported mechanisms. | Apply a representative setting of each supported family; unavailable operations are reported explicitly. |
| FR05 | Resolve secret references without including secret values in ordinary configuration, events or logs. | Canary secret is absent from exported records and unauthorized responses. |
| FR06 | Discover runtime, extension, protocol versions and supported operations before accepting work. | Incompatible versions or absent capability cause typed refusal. |
| FR07 | Bind an agent and assignment identified by 7codagents-orch to an owned native session with explicit scope and expiration. | A second agent cannot access the session without a grant; expired grants fail. |
| FR08 | Delegate bounded work to Agent Zero (A), preserve session identity and return native response and artifacts. | A configured model completes a fixture delegation; the response remains an observation. |
| FR09 | Invoke native operations directly (B), without auxiliary model calls for deterministic actions. | Open, inspect and capture a fixture page with model transport disabled; verify captured content. |
| FR10 | Expose typed browser, desktop, terminal, files, documents and supported knowledge/tool operations. | Run a conformance fixture for each advertised operation; unknown names fail. |
| FR11 | Compose A and B in one assignment with explicitly shared or separate session resources. | Mixed-mode fixture correlates both operations; conflicting resource ownership is refused. |
| FR12 | Enforce grants, operation allowlists, input bounds and environment restrictions at the actual boundary. | Cross-session and out-of-scope operations are refused, including direct endpoint bypass attempts. |
| FR13 | Track operation identity and durable intent before external dispatch. | Restart after recorded intent does not cause automatic duplicate dispatch. |
| FR14 | Expose operation status, deadlines, cancellation request and confirmed termination separately. | Cancel a long operation; only verified termination is reported as cancelled. |
| FR15 | Recover instance and operation state following controller or transport failure. | Kill controller during a fixture; inspect original operation; ambiguous effects stay unknown. |
| FR16 | Emit correlated, ordered bridge events with bounded diagnostic content. | Reconnect after a cursor; detect gaps and retain operation identity. |
| FR17 | Export artifacts with size, digest, media type, source operation and input revision. | Verify received bytes; reject traversal, symlink escape and size violations. |
| FR18 | Enforce configured CPU, memory, concurrency and time bounds where supported; report unsupported controls. | Inspect actual container limits; saturate concurrency; reject mandatory unsupported controls. |
| FR19 | Upgrade and roll back compatible runtime/extension/configuration sets with explicit data migration handling. | Failed readiness restores a compatible prior set or reports blocked recovery; no silent data loss. |
| FR20 | Provide CLI, versioned API and Go SDK for lifecycle and execution, with a provider adapter in 7codagents-orch. | CLI and SDK exercise the same service contract and error categories; Embedded and Managed consumers route scoped requests through 7codagents-orch. |
| FR21 | Package bridge executable with native extension, scripts, contracts and default configuration. | Clean machine with required engine installs without local Go/Python build tools. |
| FR22 | Diagnose availability, configuration drift, compatibility and failed operations without exposing credentials. | Doctor distinguishes engine unavailable, incompatible extension and unhealthy runtime. |

## Rules and quality requirements

- BR01: 7codagents-orch owns mission outcomes and agent authorization; bridge owns runtime operations; Agent Zero owns native execution. A successful native call is not a verified mission.
- BR02: A and B are explicit modes; no silent fallback from B to A.
- BR03: No unrestricted Python dispatch, arbitrary import, reflective method selection or administrative Docker access for agents.
- BR04: Session and operation identities bind instance generation, agent, assignment and grant. Replaced instances cannot accept stale handles.
- BR05: Unsupported mandatory enforcement fails closed; a container is not proof of hostile-code isolation.
- BR06: Unknown external effects are never automatically retried. Duplicate operation IDs return existing state when inputs match, otherwise conflict.
- BR07: Desired configuration revisions and instance changes are serialized per instance. Destructive operations and data removal require explicit administrator authority.
- BR08: Secrets remain scoped; all external input and provider results are untrusted.
- QR01: Stable versioned JSON contracts; bounded request, response and artifact sizes; structured errors.
- QR02: Local-first operation; no mandatory hosted control plane. Docker and model services remain explicit runtime dependencies.
- QR03: Build without requiring CGO where dependencies permit; verify Linux amd64 and arm64 separately.
- QR04: Logs and events distinguish intent, observation, confirmed result and unknown outcome; no claims based solely on exit status.
- QR05: Maintain a compatibility manifest for image digest, native extension and API version; test each supported combination.

## Verification

Unit tests cover state transitions, authorization, reconciliation, configuration and errors. Contract tests cover Go/Python request and response shapes. Native integration tests run pinned Agent Zero with a disposable project, local fixture server and isolated credentials. Mixed-mode end-to-end tests prove binding to 7codagents-orch; no real-agent support is claimed from fake tests alone.
