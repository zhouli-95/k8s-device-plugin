# Topology-aware device allocation

## Summary

In native mode, the plugin uses a topology configuration file to recommend
devices on a single node. It considers connectivity both within the requested
set and among the devices left for future workloads.

## Motivation

GPUs often exchange data over dedicated links or PCIe. Two devices under
the same PCIe switch can typically communicate faster than devices on
different NUMA nodes. A Pod's device count alone tells kubelet nothing
about which devices communicate efficiently.

The Kubernetes Device Plugin API lets kubelet ask for a recommendation
through `GetPreferredAllocation`. By describing device connections in a
configuration file, users can compare different topologies with the same
Pod request, even when using virtual devices.

- **Goals** — Recommend the highest-scoring feasible set for the configured topology and let users verify how topology changes affect that choice.
- **Non-Goals** — Selecting a node for a Pod or modeling connections between nodes.

## User Stories

- As a cluster operator, I want to describe PCIe paths and device links so that the plugin can account for both when recommending devices.
- As a learner, I want to compare different topologies while keeping the Pod request fixed so that I can explain why the preferred pair changes.

## Functional Requirements

- **FR-01** — For each container, recommend only sets of the requested size drawn from the available IDs and containing every required ID. Return no preferred IDs if no such set exists.
- **FR-02** — Maximize the combined score of the selected and remaining devices. Count each unordered pair within each group once and exclude connections between groups. Return no preferred IDs if the best score is zero.
- **FR-03** — Use the PCIe paths, NUMA locations and direct links in the active configuration for every recommendation. For a fixed request, changing the topology must change the recommendation if a different set becomes optimal.
- **FR-04** — Break ties by preferring the higher selected-group score, then the lexicographically smallest sequence of ascending device indices.
- **FR-05** — When topology is omitted, return no preference so kubelet can follow its usual allocation process.

## Workflow and Key APIs

1. The operator maps device IDs to indices in `topology.northbound.deviceLocations`. Each `pciePath` runs from device to host through switches and an optional final host bridge. Entries in `topology.southbound.links` identify endpoints by index (`from` and `to`).
2. Kubelet calls `GetPreferredAllocation` with `AvailableDeviceIDs`, `MustIncludeDeviceIDs` and `AllocationSize` for each container. The plugin returns preferred `DeviceIDs` in request order.
3. Kubelet chooses the final IDs and passes them to `Allocate`. The recommendation reserves no devices.

The plugin uses the first matching class below, based on
[NVIDIA’s topology terminology](https://docs.nvidia.com/deploy/nvidia-smi/index.html#topology).

| Class | Relationship | Score |
| --- | --- | ---: |
| PIX | Both devices connect directly to the same PCIe switch | 50 |
| PXB | The devices share a PCIe switch farther up the path | 40 |
| PHB | The devices share a PCIe host bridge | 30 |
| NODE | The devices are on the same NUMA node | 20 |
| SYS | The devices are on different NUMA nodes | 10 |

The plugin also uses SYS if either PCIe path is missing or no class matches.

For each indexed pair, add `bandwidth × count` for a configured southbound
link, or zero if there is no link.

## Acceptance Criteria

Follow the [2fc4 guide](../guides/topology-aware-allocation.md) on a single
node. For each scenario, create a Pod requesting four `example.com/dev`
devices. Run `ls -1 /dev/compute-device*` inside the container to check
which devices it received.

| Before creating the Pod | Expected devices in the container |
| --- | --- |
| All eight devices are free | `/dev/compute-device001` through `/dev/compute-device004` |
| The first Pod has been deleted and a new Pod holds only `/dev/compute-device001` | `/dev/compute-device005` through `/dev/compute-device008` |
| Both Pods have been deleted and all devices are free again | `/dev/compute-device001` through `/dev/compute-device004` |
| The plugin is deployed without topology information and all devices are free | Any four distinct compute devices |

## Limitations

- This policy applies to native mode. Kubelet may assign different devices.

## History

- 2026-12-19 — Compared three deployment overlays with the same available devices to illustrate how remaining connectivity affects the recommendation.

## References

- [Kubernetes Device Plugins](https://kubernetes.io/docs/concepts/extend-kubernetes/compute-storage-net/device-plugins/) — Roles of `GetPreferredAllocation` and `Allocate`.
- [Kubernetes Device Plugin API v1beta1](https://github.com/kubernetes/kubernetes/blob/master/staging/src/k8s.io/kubelet/pkg/apis/deviceplugin/v1beta1/api.proto) — Request and response fields.
