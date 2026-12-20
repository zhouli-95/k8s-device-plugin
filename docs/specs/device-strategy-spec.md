# Device injection strategies

## Summary

The `--device-strategy` option controls how allocated devices become
available inside a container. Operators can change the injection mechanism
without changing the resource request in the Pod.

## Motivation

Some runtimes accept device paths directly. Others can resolve device names
through the Container Device Interface (CDI). A workload should be able to
open the same configured paths with either mechanism.

- **Goals** — Support direct injection and two ways to request CDI devices. Let users verify the active strategy inside the container.
- **Non-Goals** — Select devices, change how many units a node advertises or enable CDI in the container runtime.

## User Stories

- As a cluster operator, I want to choose an injection method supported by my runtime.
- As a workload author, I want to keep the same Pod manifest and device paths when the operator changes strategies.

## Functional Requirements

- **FR-01** — Use `native` by default. Accept `native`, `cdi-annotation` and `cdi-cri` through `--device-strategy` or the plugin's `DEVICE_STRATEGY` environment variable.
- **FR-02** — In both `native` and `share` plugin modes, expose the assigned compute devices and all configured control devices at their configured container paths with read/write access.
- **FR-03** — Set `DEVICE_STRATEGY` in the requesting container to the selected strategy.
- **FR-04** — Changing the strategy alone must preserve the advertised resource name and capacity.

## Workflow and Key APIs

The plugin mode determines whether a resource unit represents a device or
a share. The injection strategy takes effect after kubelet chooses the IDs.

At startup, the plugin writes a CDI specification under `/var/run/cdi` on
the node. Each CDI entry maps a device or share to its compute and control
paths. The specification also sets `DEVICE_STRATEGY`.

When kubelet calls `Allocate`, the plugin responds for each container.

| Strategy | What the plugin returns | How the container gets its devices |
| --- | --- | --- |
| `native` | Device paths, permissions and environment variables | Kubelet passes the settings directly to the runtime |
| `cdi-annotation` | Container annotations listing qualified CDI names | The runtime reads the annotations and applies the matching CDI entries |
| `cdi-cri` | Qualified names in `CDIDevices` | Kubelet passes the names through the Container Runtime Interface (CRI) for the runtime to resolve |

## Acceptance Criteria

Follow the [device strategy guide](../guides/device-strategy.md) on a node
with containerd. Recreate the same Pod requesting one `example.com/dev`
after each change. Use `crictl inspect` on the node to compare the current
container's request with its resulting OCI device paths when the runtime
includes these details.

| Requirement | Given | When | Then |
| --- | --- | --- | --- |
| FR-01, FR-03 | No strategy is set | Read `DEVICE_STRATEGY` inside the Pod | It is `native` |
| FR-01, FR-03 | The CDI overlay is deployed | Read `DEVICE_STRATEGY` inside the Pod | It is `cdi-annotation` |
| FR-01, FR-03 | The operator selects `cdi-cri` | Read `DEVICE_STRATEGY` inside the Pod | It is `cdi-cri` |
| FR-01 | Native injection is active | Inspect `info.config.devices` | The request lists the compute and control paths directly |
| FR-01 | CDI annotations are active | Inspect `info.config.annotations` | A `cdi.k8s.io/` annotation contains the qualified device name |
| FR-01 | CDI through CRI is active | Inspect `info.config.cdi_devices` or `info.config.cdiDevices` | The list contains the qualified device name |
| FR-02 | Any supported strategy is active | Inspect `info.runtimeSpec.linux.devices` | The configured compute path for the assigned device and the control path are both present |
| FR-02 | Any supported strategy is active | Inspect the container's device paths | Exactly one `/dev/compute-device*` and `/dev/control-device` are present and accessible for reading and writing |
| FR-04 | Only the strategy changes | Check node capacity after each rollout | The node still reports eight units of `example.com/dev` |

## Limitations

- CDI injection requires a runtime that can read the generated specification and process the selected request format. The plugin does not retry with direct injection if CDI fails.

## References

- [Kubernetes device plugins](https://kubernetes.io/docs/concepts/extend-kubernetes/compute-storage-net/device-plugins/) describes the allocation response and support for CDI device names.
