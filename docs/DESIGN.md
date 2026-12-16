# System design

Revision 0.2

[PROBLEM.md](PROBLEM.md) and [SPEC.md](SPEC.md) define the problem and requirements; [ARCHITECTURE.md](ARCHITECTURE.md) describes implementation.

## 1. Context view

```mermaid
flowchart LR
    U[Engineer] --> M[7orchbridge administration]
    A[Software engineering agents] --> O[7codagents-orch]
    O -->|Scoped provider request| G[7orchbridge execution interface]
    M --> R[Runtime management]
    G --> N[Native integration]
    R --> E[Docker Engine]
    N --> Z[Agent Zero runtime]
    E --> Z
    Z --> X[Browser, desktop, terminal, files and tools]
    G -->|Events and artifacts| O
```

The administrative interface is separate from the execution interface. The integration boundary is system-to-system: 7codagents-orch calls the bridge via its provider adapter in either Embedded or Managed mode. Agent-facing tools are exposed by 7codagents-orch; individual agents do not require bridge credentials or a direct connection. The bridge does not schedule missions or choose agents. 7codagents-orch supplies agent and assignment identity, constraints and input revision; bridge enforces the grant locally and returns observations. Agent Zero is the original runtime, not a replacement for 7codagents-orch.

## 2. Domain view

| Entity | Identity and responsibility |
|---|---|
| RuntimeRelease | Immutable upstream image digest, native extension and compatible protocol versions. |
| Instance | Managed runtime identity, current generation, desired configuration and actual health. |
| Configuration | Versioned settings and secret references for an instance. |
| Grant | Authorized agent, assignment, instance generation, allowed operations, resource scope and expiry. |
| Capability | Named versioned operation, input/output schema and enforcement properties. |
| Session | Bridge identity linked to native context/resource handles and grant. |
| Operation | Immutable request identity, mode, input digest, deadline, state and result reference. |
| Event | Sequenced observation with source and operation correlation. |
| Artifact | Immutable content digest and metadata tied to an operation and input revision. |

```mermaid
erDiagram
    RUNTIME_RELEASE ||--o{ INSTANCE : runs
    INSTANCE ||--o{ CONFIGURATION : versions
    INSTANCE ||--o{ GRANT : scopes
    INSTANCE ||--o{ CAPABILITY : exposes
    GRANT ||--o{ SESSION : authorizes
    SESSION ||--o{ OPERATION : executes
    CAPABILITY ||--o{ OPERATION : serves
    OPERATION ||--o{ EVENT : emits
    OPERATION ||--o{ ARTIFACT : produces
```

A delegation is an operation of mode A; direct invocation is mode B. Capabilities may be instance-specific. Sessions can share native resources only through explicit leases under a compatible grant. Agent and assignment identifiers refer to 7codagents-orch entities, not duplicate mission records.

## 3. Functional view

| Responsibility | Behavior | Requirements |
|---|---|---|
| Runtime management | Provision, inspect and reconcile owned instances; preserve data and manage upgrades. | FR01–03, FR18–19, FR21–22 |
| Configuration management | Validate desired state, apply native settings, inspect drift and resolve secret references. | FR03–05 |
| Native integration | Discover supported operations, bind original runtime functions and negotiate compatibility. | FR06, FR09–10 |
| Agent integration | Validate grants, bind sessions, delegate or invoke, coordinate resource leases. | FR07–12 |
| Operational management | Persist intent, supervise operations, reconcile uncertain effects, relay events and artifacts. | FR13–18 |
| Interfaces | Provide administration and execution contracts. | FR20–22 |

## 4. Behavioral view

### Instance lifecycle

```mermaid
stateDiagram-v2
    [*] --> Absent
    Absent --> Provisioning
    Provisioning --> Stopped
    Provisioning --> Degraded
    Stopped --> Starting
    Starting --> Ready
    Starting --> Degraded
    Ready --> Stopping
    Stopping --> Stopped
    Ready --> Degraded
    Degraded --> Starting
    Stopped --> Upgrading
    Upgrading --> Starting
    Upgrading --> Degraded
    Stopped --> Removing
    Removing --> Absent
```

Desired state is Running or Stopped, with explicit administrative removal. Observed state is separate. Ready requires engine health and a compatible native handshake, not merely a running container. Upgrades drain work, stop, preserve recoverable data, apply the new release and verify readiness. A failed upgrade does not overwrite an incompatible volume with an older runtime.

### Operation lifecycle

```mermaid
stateDiagram-v2
    [*] --> Accepted
    Accepted --> Dispatching
    Accepted --> Rejected
    Dispatching --> Running
    Dispatching --> Unknown
    Running --> Completed
    Running --> Failed
    Running --> Cancelling
    Running --> Unknown
    Cancelling --> Cancelled
    Cancelling --> Completed
    Cancelling --> Unknown
    Unknown --> Running
    Unknown --> Completed
    Unknown --> Failed
    Unknown --> Cancelled
```

Dispatching means durable intent exists and dispatch may have occurred. Completed means the native operation returned a confirmed outcome, not that the engineering task passed. Unknown blocks automatic replay. Cancellation before dispatch can terminate without external execution. Deadlines request termination; confirmed termination requires native or process evidence. Unknown states can be resolved only by correlated evidence or explicit operator handling that preserves uncertainty.

### Mixed-mode interaction

```mermaid
sequenceDiagram
    participant O as 7codagents-orch
    participant B as Bridge
    participant P as Native extension
    participant Z as Agent Zero
    O->>B: Open session with grant
    B->>P: Bind native context
    P-->>B: Native handle
    B-->>O: Scoped session ID
    O->>B: A - delegate research
    B->>B: Validate and persist intent
    B->>Z: Native agent request
    Z-->>B: Response and context
    B-->>O: Observations
    O->>B: B - browser.open and screenshot
    B->>B: Validate and persist intent
    B->>P: Typed direct operation
    P->>Z: Native browser runtime call
    Z-->>P: Native result
    P-->>B: Result and artifact reference
    B-->>O: Correlated events and artifact
```

A and B may use different native contexts, or share a context only when the runtime and grant explicitly allow it. Direct operations never implicitly initiate model reasoning.

### Reconciliation

Read desired revision and actual engine state, check ownership and active leases, compute the smallest safe change, execute it, then inspect observed state. Serialize changes per instance. Never delete unrelated resources. After interruption, recover from durable intent and actual resource identity; do not infer success from an absent process or missing response.

## 5. Information view

Canonical objects: release manifest, desired configuration, instance record, grant, session, operation, event and artifact manifest. Store operation intent before dispatch; commit state and event together. Event sequence is assigned by bridge, native ordering remains source metadata. Artifact bytes are outside the event journal; store digest, length, media type, provenance and retention policy. Export events using cursors with explicit gaps. Configuration includes references, not secrets. 7codagents-orch retains its own mission records and independently verifies returned artifacts.

## 6. Security view

The host administration boundary controls Docker and runtime configuration. The execution boundary accepts authenticated scoped grants, not administrative credentials. The Python extension checks operation identity and allowlisted arguments again; native endpoints must not be reachable by untrusted agents outside the gateway. Restrict container mounts, networking, CPU/memory, credentials and resource access. Do not mount the Docker socket inside Agent Zero. Project context is logical separation, not a sandbox. Use dedicated instances for mutually untrusted workloads; reject operations requiring controls that cannot be enforced. Do not expose generic Python imports or arbitrary runtime method dispatch. Terminal execution is explicitly privileged within its granted environment, with bounded inputs and outputs.

## 7. Deployment view

```mermaid
flowchart TB
    subgraph HOST[Linux host]
      O[7codagents-orch] --> B[7orchbridge Go executable]
      B --> S[(Bridge state and artifacts)]
      B --> D[Docker Engine]
      subgraph C[Managed Agent Zero container]
        P[Native Python extension] --> R[Original runtime]
        R --> V[(Persistent user data)]
      end
      B -->|Private authenticated HTTP| P
      D --> C
    end
```

Bridge is one Go application, callable through CLI or service API, with a separately running native Python extension inside the existing runtime. The container image, extension and protocol are a compatible release set. Host storage owns bridge metadata; runtime data is persisted separately. The architecture defines packaging and actual interfaces.
