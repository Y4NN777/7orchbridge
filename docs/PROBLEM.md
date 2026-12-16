# Problem and product scope

Revision 0.1 — 2026-12-15

## Purpose

**7orchbridge is a programmable runtime integration layer connecting 7orch agents to Agent Zero.**

7orch agents need access to the operational environment of Agent Zero without having to install, configure or operate it themselves, or route every action through another language model. The bridge manages the original runtime and makes its native capabilities available through a stable interface. It is infrastructure for 7orch, not another coding agent or mission orchestrator.

## Users and boundaries

The engineer installs and administers the bridge. 7orch is its programmatic consumer and owns missions, assignments, authorization and final verification. Agent Zero owns its native execution mechanisms. A 7orch agent uses a scoped session granted by 7orch; it does not receive administrative access to the bridge or the container engine.

## Product scope

| Area | Expected outcome |
|---|---|
| Runtime management | Install, inspect, start, stop, restart, upgrade, roll back and remove managed Agent Zero instances. |
| Configuration | Apply versioned instance, project, profile, provider, model, skill and plugin settings through native configuration mechanisms; manage secret references separately. |
| Native integration | Execute original runtime functions through a native Python extension, without reimplementing Agent Zero. |
| Agent integration | Bind 7orch agent identities and assignments to scoped native sessions; support delegation (A) and direct invocation (B) together. |
| Operational capabilities | Browser, desktop, terminal, files, documents, knowledge and installed tools; expose only supported and granted operations. |
| Operations | Track health, sessions, resource limits, cancellation, recovery, events and artifacts. |
| Distribution | Install one bridge executable with embedded integration assets; provision a compatible external runtime. |

## Representative uses

- An engineer provisions a fresh instance using a pinned runtime and configuration, then checks its readiness without editing the container manually.
- A 7orch agent delegates a research task to Agent Zero and receives the result and its associated artifacts.
- The same 7orch agent directly opens a browser, inspects a page and takes a screenshot without starting an auxiliary model conversation.
- An administrator upgrades a runtime, checks compatibility and restores the previous supported configuration if the upgrade fails.
- After a lost connection, 7orch queries the original operation rather than blindly executing it again.

## Success measures

Measure installation success, configuration convergence, native capability coverage, invocation latency, model usage in mode B, cancellation confirmation, restart recovery, resource use, and integration failures. Compare native direct calls against bridge calls using identical inputs. Measure the two modes independently and in combination. Establish baselines before making performance claims.

## Outside scope

No new reasoning engine, mission scheduler, general-purpose container platform, replacement browser or desktop implementation, mandatory hosted service, or guarantee of arbitrary upstream plugin compatibility. The first supported deployment is Linux with Docker. Other providers or platforms are not required for the first release.
