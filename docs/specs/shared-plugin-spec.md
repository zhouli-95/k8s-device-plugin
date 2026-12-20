# Shared device allocation

## Summary

In `share` mode, several Pods can use the same compute device at the same
time. The operator sets how many shares each device provides. A Pod requests
shares through a Kubernetes resource limit.

## Motivation

In native mode, a Pod that requests one device occupies it even when the
workload uses little of its capacity. For workloads that can safely use a
device concurrently, sharing lets more Pods run on the same node.

- **Goals** — Let operators limit concurrent allocations per device and let users request shared access by name.
- **Non-Goals** — Partition device memory, enforce fair execution time or guarantee throughput.

## User Stories

- As a cluster operator, I want to set the number of shares per device so I can control how many workloads can use it concurrently.
- As a workload author, I want to request shared access and use the device through its usual path inside my container.

## Functional Requirements

- **FR-01** — In `share` mode, advertise `<domain>/shared-<resource-name>` instead of the native resource. The default plugin mode is `native`.
- **FR-02** — Provide four shares per compute device by default. Apply the configured share count uniformly to all compute devices. A zero or negative count produces no shares.
- **FR-03** — Give each allocated container read/write access to the compute device behind each assigned share and to the configured control devices. Shares of the same device expose the same container path.
- **FR-04** — Each allocated share consumes one unit of the shared resource. Once a Pod releases its shares, other Pods can use them.

## Workflow and Key APIs

1. The operator deploys the [share overlay](../../deployments/kustomize/overlays/share/kustomization.yaml), which sets `--plugin-mode=share`. The operator can set `--share-number` or `SHARE_NUMBER` to change the number of shares per device.
2. The plugin reports shares to kubelet through `ListAndWatch`. With eight healthy compute devices and four shares each, the node advertises 32 units of `example.com/shared-dev`.
3. The [sample Pod](../../examples/shared-dev-example.yaml) requests one share in its container limits.

   ```yaml
   resources:
     limits:
       example.com/shared-dev: 1
   ```

4. The scheduler finds a node with a free share. Kubelet selects the share and calls `Allocate`. The plugin supplies the device paths directly with the default `native` injection strategy, or references CDI devices with `cdi-cri` or `cdi-annotation`.

## Acceptance Criteria

Use a single test node with no other workloads requesting shared devices.
For the concurrency scenarios, configure only `/dev/compute-device001` and
set `--share-number=2`. Give each Pod a unique name and request one share
per Pod.

| Requirement | Given | When | Then |
| --- | --- | --- | --- |
| FR-01, FR-02 | The unmodified share overlay is running | Inspect the node's allocatable resources | The node reports 32 units of `example.com/shared-dev` |
| FR-02 | One compute device provides two shares | Inspect the node's allocatable resources | The node reports 2 units of `example.com/shared-dev` |
| FR-03 | Both shares are free | Start two Pods and inspect `/dev` in each container | Both Pods run concurrently and both see `/dev/compute-device001` and `/dev/control-device` |
| FR-04 | Both Pods are running | Create a third Pod | The third Pod stays Pending with an insufficient `example.com/shared-dev` scheduling event |
| FR-04 | The third Pod is waiting for a share | Delete one running Pod | The waiting Pod starts and sees `/dev/compute-device001` |

## Limitations

- A share grants access to a device. Two shares can map to the same device, so requesting two shares does not guarantee two distinct device paths.
- Share mode provides no topology preference. Kubelet chooses which shares a container receives.
