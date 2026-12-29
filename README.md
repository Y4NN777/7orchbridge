# 7orchbridge

**Give your agents access to an operational environment.**

7orchbridge connects [7codagents-orch](https://github.com/Y4NN777/7codagents-orch) to [Agent Zero](https://github.com/agent0ai/agent-zero), making its native agents, tools and runtime capabilities available through a programmable interface.

The orchestrator owns the mission. The bridge manages the integration. Agent Zero provides the runtime.

## Two ways to use Agent Zero

- **Delegate a task** when an agent needs to reason about what to do next. The orchestrator grants a scoped session and reviews the result.
- **Invoke a capability directly** when the action is already known. For example, capture a local page in a browser without asking another model to decide how.

A mission can call for both. The bridge keeps the two paths explicit so the engineer can decide when a model is needed.

## Local preview

The preview supports a pinned Docker runtime, authenticated discovery, native contexts and direct browser capture on a local page. Model-backed delegation and combined missions still need qualification.

Start with [the local setup guide](docs/LOCAL-PREVIEW.md). It covers installation, runtime checks, recovery and the Go SDK. The default setup runs offline.

## Documentation

[Scope](docs/PROBLEM.md) · [Specification](docs/SPEC.md) · [Design](docs/DESIGN.md) · [Architecture](docs/ARCHITECTURE.md) · [Verification records](docs/verification/) · [Engineering instructions](AGENTS.md)

## License

Pending a licensing decision. See [NOTICE](NOTICE).
