# 7orchbridge

**A programmable runtime integration layer connecting 7codagents-orch to Agent Zero.**

7orchbridge enables 7codagents-orch to use Agent Zero as a native operational environment and make its capabilities available to the agents it manages or extends. It manages its installation, configuration, execution and lifecycle, while providing direct access to its agents, tools and runtime capabilities.

Built with Go, Python and Bash.

## Capabilities

- **Runtime management:** install, configure, start, stop, update and supervise Agent Zero instances.
- **Native integration:** access Agent Zero's internal functions and runtimes without reimplementing them.
- **Agent delegation:** allow 7codagents-orch to delegate scoped tasks to Agent Zero agents.
- **Direct execution:** use browser, desktop, terminal, filesystem and document capabilities without an additional reasoning model when unnecessary.
- **Session management:** create, track, interrupt and recover execution sessions.
- **Configuration management:** manage models, profiles, plugins, resources and permissions.
- **Events and artifacts:** collect execution results, logs, files and observations.
- **Programmable interfaces:** control the infrastructure through a CLI, API and Go SDK.

## How it works

7orchbridge provides two complementary integration modes:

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

**Early development — v0.2 Design**

The product requirements, system design and software architecture are established. Runtime integration, native bindings and conformance tests are the next implementation steps.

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
