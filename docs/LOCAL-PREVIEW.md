# Run the local preview

**Local preview — authenticated native contexts and persisted project inheritance**

See the [configuration procedure](verification/I2.md) and [offline context setup and SDK](verification/native-context.md). The [mode B browser qualification](verification/browser.md) covers a local page. Mode A remains under development.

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

`make package` produces a Linux amd64 archive in `bin/`. The image is separate. The extracted executable includes the plugin and the diagnostic probe. The release manifest identifies the one accepted image. The packaged command does not need a host Python interpreter. See the [local qualification record](verification/I1.md) in the source tree.

The 0.4.0 extension advertises browser.capture on protocol 1. The unit tests use a simulated Docker API and a stub native base class. They cover ownership, generation changes, partial installation and protocol rejection. A running container alone gives no evidence of authenticated discovery, runtime compatibility or successful work. Empty native sessions are supported. Model delegation and arbitrary site navigation remain outside the qualified scope. See the [integration sequence](ARCHITECTURE.md).

## Auxiliary agent delegation

[Mode A](verification/delegation.md) accepts a scoped text request only after explicit administrator opt-in. Authentication has been checked against the pinned runtime. A model-backed response still requires qualification.

## Operation control

Use the [private session SDK](../sdk/go/control.go) to read a deadline or
request cooperative cancellation. Keep the session socket on the controller.
The [browser verification record](verification/browser.md#operation-control)
describes crash recovery, evidence and the limits of native interruption.
