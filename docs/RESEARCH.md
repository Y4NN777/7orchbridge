# Engineering investigation

Revision 0.2

## Focus

Reuse the native Agent Zero runtime through 7codagents-orch while managing its operational lifecycle through a compiled integration program. Research supports the design; it is not another product specification.

## Source observations

Agent Zero source inspected in the preceding design investigation at `a6e41ca5330af21371f15fc62798f09f0393eedb`. 7codagents-orch repository was inspected at `67ef8ffd8a2a4c95119f851075f5d92b7cf14bfe`.

| Source | Observation and design consequence |
|---|---|
| [Agent Zero README](https://github.com/agent0ai/agent-zero/blob/a6e41ca5330af21371f15fc62798f09f0393eedb/README.md) | Linux workspace, browser, desktop, projects, plugins and Docker distribution support native reuse. |
| [Dockerfile](https://github.com/agent0ai/agent-zero/blob/a6e41ca5330af21371f15fc62798f09f0393eedb/docker/run/Dockerfile) and [run script](https://github.com/agent0ai/agent-zero/blob/a6e41ca5330af21371f15fc62798f09f0393eedb/docker/run/fs/exe/run_A0.sh) | Original runtime depends on container setup and bootstrap manager. Preserve startup behavior while controlling version drift. |
| [Plugin guide](https://github.com/agent0ai/agent-zero/blob/a6e41ca5330af21371f15fc62798f09f0393eedb/docs/developer/plugins.md) | Local plugin layout supports a separately packaged extension. Endpoint registration must be proven in the actual distribution. |
| [External API](https://github.com/agent0ai/agent-zero/blob/a6e41ca5330af21371f15fc62798f09f0393eedb/api/api_message.py) | Native delegation accepts context, project, profile, attachments and returns context and response. |
| [MCP server](https://github.com/agent0ai/agent-zero/blob/a6e41ca5330af21371f15fc62798f09f0393eedb/helpers/mcp_server.py) | Conversation-oriented send/finish tools are insufficient for direct deterministic operations. |
| [Browser runtime](https://github.com/agent0ai/agent-zero/blob/a6e41ca5330af21371f15fc62798f09f0393eedb/plugins/_browser/helpers/runtime.py) | Async browser runtime and native methods allow a typed direct bridge without new browser implementation. |
| [Settings](https://github.com/agent0ai/agent-zero/blob/a6e41ca5330af21371f15fc62798f09f0393eedb/helpers/settings.py) | Native read, delta, merge and apply functions favor native configuration ownership. |
| [Code execution](https://github.com/agent0ai/agent-zero/tree/a6e41ca5330af21371f15fc62798f09f0393eedb/plugins/_code_execution) | Persistent local/SSH shell sessions need explicit ownership, cancellation and output bounds. |
| [Terminate API](https://github.com/agent0ai/agent-zero/blob/a6e41ca5330af21371f15fc62798f09f0393eedb/api/api_terminate_chat.py) | Chat removal is not demonstrated termination of all external effects. |
| [7codagents-orch architecture](https://github.com/Y4NN777/7codagents-orch/blob/67ef8ffd8a2a4c95119f851075f5d92b7cf14bfe/docs/ARCHITECTURE.md) | Existing orchestration distinguishes A and B; bridge supplies native integration without duplicating mission control. |

## Consequential choices

| Choice | Rationale |
|---|---|
| Go controller + Python native extension | Preserve native object/session behavior without embedding Python in Go; stable typed process boundary. |
| Docker/OCI instead of manually reproducing runtime dependencies | Reuse original Linux environment and deployment; pin the compatible image and extension. |
| HTTP/JSON instead of FFI or mandatory gRPC | Simple local interoperability, observable requests and independent language toolchains. |
| Native plugin instead of mandatory upstream fork | Keep integration small; versioned compatibility tests manage internal API changes. |
| Durable local state and reconciliation | External side effects may outlive a controller; record intent and observe actual state. |

Agent Zero root license was inspected as MIT. Preserve applicable notices if distributing code or images; audit dependencies and redistributed assets. This is not a completed license review of the image.

## Verification focus

Run pinned image and extension, verify authenticated plugin loading, apply/read back native configuration, prove direct browser invocation with no model call, exercise native delegation with scoped credentials, test cancellation and lost responses, and inspect resource/network restrictions. Compare direct native vs bridge results using identical fixtures. Measure startup and call overhead before optimizing. Source inspection establishes a plausible integration route; no runtime experiments were executed here.
