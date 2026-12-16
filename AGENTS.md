# Engineering instructions — 7orchbridge

Apply [ETF](https://github.com/MF-Open-Space/ETF) as iterative Frame, Design, Build and Verify activities. The product connects **7codagents-orch to Agent Zero**, not individual agent runtimes. Preserve the separation of mission orchestration, runtime integration and native execution.

## Read before changing behavior

- `docs/PROBLEM.md`: purpose and boundaries.
- `docs/SPEC.md`: requirements, invariants and acceptance checks.
- `docs/DESIGN.md`: domain, responsibilities and interactions.
- `docs/ARCHITECTURE.md`: interfaces, stack, packaging and implementation slices.
- `docs/RESEARCH.md`: source observations and integration rationale.

Load relevant sections on demand. Keep requirements, design and observed evidence coherent. Do not repeat research or reopen accepted choices without consequential evidence.

## Build and verify

1. Select a behavioral slice and requirement IDs; inspect actual repository and upstream pinned runtime before editing.
2. Use Go for controller, CLI and SDK, Python for native plugin, Bash for small operations. Prefer standard libraries, explicit interfaces and composition; no empty speculative packages.
3. Preserve both modes A and B. Direct calls must not silently invoke a model. Keep mission decisions in 7codagents-orch; do not duplicate Agent Zero runtime implementations.
4. Define versioned contracts and negative fixtures before claiming compatibility. Use fake adapters for deterministic unit tests and actual pinned Agent Zero for integration tests. Keep one `make check` entry point.
5. Protect administration, secrets, filesystem and native endpoints. No arbitrary reflective dispatch, engine socket exposure or production credentials in fixtures. Refuse unsupported mandatory controls; reconcile unknown effects before retrying.
6. Record actual commands, commit, runtime/image digest, extension version, outputs, failed/skipped checks and limitations. A model assertion or process exit is not evidence of mission success. Preserve upstream notices and record material AI assistance.
7. Make focused reversible commits. Do not push, merge, deploy or modify external resources without authority. Start with I1, then follow the dependency sequence; both A and B are required for the integrated release.
