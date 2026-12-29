# 7orchbridge

**A programmable runtime integration layer connecting 7codagents-orch to Agent Zero.**

7orchbridge enables 7codagents-orch to use Agent Zero as a native operational environment and make its capabilities available to the agents it manages or extends. It manages its installation, configuration, execution and lifecycle, while providing direct access to its agents, tools and runtime capabilities.

Built with Go, Python and Bash.

## Planned capabilities

- **Runtime management:** install, configure, start, stop, update and supervise Agent Zero instances.
- **Native integration:** access Agent Zero's internal functions and runtimes without reimplementing them.
- **Agent delegation:** allow 7codagents-orch to delegate scoped tasks to Agent Zero agents.
- **Direct execution:** use browser, desktop, terminal, filesystem and document capabilities without an additional reasoning model when unnecessary.
- **Session management:** create, track, interrupt and recover execution sessions.
- **Configuration management:** manage models, profiles, plugins, resources and permissions.
- **Events and artifacts:** collect execution results, logs, files and observations.
- **Programmable interfaces:** control the infrastructure through a CLI, API and Go SDK.

## Target architecture and invocation modes

The design calls for two complementary integration modes:

- **Agent Delegation:** delegate specialized tasks to Agent Zero's native agents.
- **Direct Invocation:** execute native tools and runtime operations through the 7codagents-orch provider interface.

```mermaid
flowchart TD
    A[Software engineering agents] --> O[7codagents-orch]
    O --> B[7orchbridge]
    B --> C[Runtime Management]
    B --> D[Agent Delegation]
    B --> E[Direct Invocation]
    C --> F[Agent Zero Runtime]
    D --> F
    E --> G[Native Python Bridge]
    G --> F
    F --> H[Browser]
    F --> I[Desktop]
    F --> J[Terminal]
    F --> K[Tools and Plugins]
    F --> L[Files and Documents]
```

7codagents-orch remains responsible for agent and mission orchestration. 7orchbridge manages the integration and operational infrastructure. Agent Zero retains its native runtime.

Both Embedded and Managed modes of 7codagents-orch use the same provider integration. The bridge is not an agent host that every agent must connect to directly.

## Architecture

7orchbridge is designed as a modular application with a native Python extension.

| Component | Technology |
|---|---|
| Core, CLI and SDK | Go |
| Native integration | Python |
| System operations | Bash |
| Runtime infrastructure | Docker / OCI |
| Communication | HTTP, JSON, SSE |
| Configuration | YAML |
| Persistence | SQLite |
| Contracts | JSON Schema, OpenAPI |
| Build and packaging | Go Toolchain, Make, go:embed |

The planned Go executable embeds the native plugin, configuration templates and contracts required to provision and connect to Agent Zero.

## Design principles

- Native integration over reimplementation.
- Programmable and deterministic runtime management.
- Clear boundaries between orchestration and execution.
- Versioned interfaces and explicit permissions.
- Local-first and self-hostable infrastructure.
- Observable and recoverable operations.
- Verification over assumptions.

## Development status

**Local preview — authenticated native contexts and persisted project inheritance**

See the [configuration procedure](docs/verification/I2.md) and [offline context setup and SDK](docs/verification/native-context.md). The [mode B browser qualification](docs/verification/browser.md) covers a local page. Mode A remains under development.

The administrator CLI talks to the local Docker Engine over its Unix socket (API 1.44). Build with Go 1.22 or later. The checks also require Python 3 and a Go race detector toolchain. The commands below use jq, Docker CLI and Bash.

```sh
make check
make build
make package
IMAGE=$(jq -r .image assets/configs/release.json)
# Finish pulling or importing the image before installing.
docker image inspect "$IMAGE" --format '{{.Id}}'
bin/7orchbridge install qualification "$IMAGE"
bin/7orchbridge start qualification "$IMAGE"
bin/7orchbridge inspect qualification "$IMAGE"
# Wait for the native UI to initialize before checking discovery.
bin/7orchbridge doctor qualification "$IMAGE"
# Only on an idle dedicated fixture
IMAGE="$IMAGE" tests/restart.sh
bin/7orchbridge stop qualification "$IMAGE"
```

Use a fresh name. Installation creates a dedicated container with an anonymous data volume at `/a0/usr`, one CPU, 3 GiB RAM, a 384 PID limit, no external network and no published ports. Stop preserves the volume. Before starting a stopped container, the controller compares the plugin files with the embedded copy. A repeated start of a running instance only inspects its Docker state. On `unknown`, inspect and reconcile the instance before any retry. Keep Docker access with the operator.

If the Docker create request times out, wait for the Engine to finish and inspect the instance. With exclusive access, use `bin/7orchbridge recover-install qualification "$IMAGE" "$GENERATION"` only after reviewing the full generation returned by inspect. Recovery requires the original created state and an empty user directory. It leaves the instance stopped for a separate start.

`make package` produces a Linux amd64 archive in `bin/`. The image is separate. The extracted executable includes the plugin and the diagnostic probe. The release manifest identifies the one accepted image. The packaged command does not need a host Python interpreter. See the [local qualification record](docs/verification/I1.md) in the source tree.

The 0.4.0 extension advertises browser.capture on protocol 1. The unit tests use a simulated Docker API and a stub native base class. They cover ownership, generation changes, partial installation and protocol rejection. A running container alone gives no evidence of authenticated discovery, runtime compatibility or successful work. Empty native sessions are supported. Model delegation and arbitrary site navigation remain outside the qualified scope. See the [integration sequence](docs/ARCHITECTURE.md).

## Auxiliary agent delegation

[Mode A](docs/verification/delegation.md) accepts a scoped text request only after explicit administrator opt-in. Authentication has been checked against the pinned runtime. A model-backed response still requires qualification.

## Operation control

Use the [private session SDK](sdk/go/control.go) to read a deadline or
request cooperative cancellation. Keep the session socket on the controller.
The [browser verification record](docs/verification/browser.md#operation-control)
describes crash recovery, evidence and the limits of native interruption.

## Documentation

The project follows the [Engineering Thinking Framework (ETF)](https://github.com/MF-Open-Space/ETF).

- [Engineering Research](docs/RESEARCH.md)
- [Problem and product scope](docs/PROBLEM.md)
- [Specification](docs/SPEC.md)
- [System Design](docs/DESIGN.md)
- [Software Architecture](docs/ARCHITECTURE.md)
- [Engineering Instructions](AGENTS.md)

## Related projects

- [7codagents-orch](https://github.com/Y4NN777/7codagents-orch) — Deterministic and programmable orchestration layer for software engineering agents.
- [Agent Zero](https://github.com/agent0ai/agent-zero) — Native agent runtime and operational infrastructure.

## License

Pending a licensing decision.
