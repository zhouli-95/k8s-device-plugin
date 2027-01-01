# Topology-aware device allocation

## Summary

In `native` mode, the plugin uses the configured topology to recommend devices on a single node. It
considers connectivity both within the requested set and among the devices left for future
workloads.

## Motivation

GPUs often exchange data over dedicated links or PCIe. Two devices under the same PCIe switch can
typically communicate faster than devices on different NUMA nodes. A Pod's device count alone tells
kubelet nothing about which devices communicate efficiently.

The Kubernetes Device Plugin API lets kubelet ask for a recommendation through
`GetPreferredAllocation`. By describing device connections in a configuration file, users can
compare different topologies with the same Pod request, even when using virtual devices.

- **Goals** — Recommend well-connected devices while preserving connectivity for future workloads
  and let users verify how topology changes affect that choice.
- **Non-Goals** — Selecting a node for a Pod or modeling connections between nodes.

## User Stories

- As a cluster operator, I want to describe PCIe paths and device links so that the plugin can
  account for both when recommending devices.
- As a learner, I want to compare different topologies while keeping the Pod request fixed so that I
  can explain why the preferred pair changes.

## Functional Requirements

- **FR-01** — For each container, an API client receives either the requested number of distinct
  available device IDs, including every required ID, or no preference. If no set satisfies the
  request, the plugin returns no preference.
- **FR-02** — Operators can expect recommendations to favor connectivity both among the requested
  devices and among those left for future workloads. When neither group has enough devices to form a
  pair, the plugin returns no preference.
- **FR-03** — Operators can change the preferred devices for a fixed request by changing the
  configured PCIe paths, NUMA locations, or direct links. When a different set becomes preferable,
  the recommendation reflects the new topology.
- **FR-04** — For equally good overall choices, the client receives the better-connected requested
  group. If those groups are also equivalent, the plugin prefers the group with the lower configured
  index at the first difference between the two ascending index lists. Reordering the available IDs
  does not change the result.
- **FR-05** — Operators can omit topology without changing workload resource requests. In that case,
  the plugin returns no preference and workloads can still receive devices.

## Workflow and Key APIs

### Configure the node

Select `native` mode and define the compute devices in `resource.computeDevices`. To enable topology
preferences, add `topology` to the same JSON configuration.

| Field | Operator input |
| --- | --- |
| `topology.northbound.deviceLocations` | Map each `deviceId` to a configured compute device ID. Assign a unique nonnegative `index` and specify its `numaNode`. |
| `pciePath` on a device location | List nodes from device to host. Each node has an `id` and a `type`. Use `switch` entries followed by an optional final `hostBridge`. Use the same ID for a shared component. |
| `topology.southbound.links` | Optionally describe direct links between distinct device indices using `from` and `to`. Set `transport` to `pcie`, `ethernet`, or `other`, and supply positive integers for `bandwidth` and `count`. |

### Request devices and inspect a recommendation

Workload authors request a quantity in the container's resource limits. For example,
`example.com/dev: 2` requests two devices without specifying their IDs or topology. The container
can inspect its assigned device paths.

API clients can query the Kubernetes v1beta1 `GetPreferredAllocation` method to inspect the plugin's
recommendation independently of Pod placement.

| Per-container field | Meaning |
| --- | --- |
| `AvailableDeviceIDs` | Device IDs eligible for this request |
| `MustIncludeDeviceIDs` | IDs that every valid recommendation must include |
| `AllocationSize` | Total number of devices requested, including required IDs |
| `DeviceIDs` in the response | Preferred IDs for the corresponding container, in container request order. An empty response or an empty ID list indicates no preference. |

## Acceptance Criteria

Use a single test node in `native` mode with resource `example.com/dev`. Configure four healthy
devices with IDs `A`, `B`, `C`, and `D`, indices 0 through 3, and container paths `/dev/accel0`
through `/dev/accel3`, respectively. For simulated devices, use `/dev/null` as each host path.
Restart the plugin after changing the configuration.

### Recommendation scenarios

Use a v1beta1 device plugin client to call `GetPreferredAllocation` on
`/var/lib/kubelet/device-plugins/dev-device-plugin.sock`. Inspect the returned `DeviceIDs`. Unless a
row specifies otherwise, request two devices from all four IDs with no required IDs. Put all devices
on NUMA node 0 under one PCIe switch and omit direct links. Start each scenario from this baseline.

For direct links, use `transport=other` and `count=1`. For example, A–B with bandwidth 100
represents the following entry in `topology.southbound.links`.

```json
{"from": 0, "to": 1, "transport": "other", "bandwidth": 100, "count": 1}
```

| Requirement | Given | When | Then |
| --- | --- | --- | --- |
| FR-01 | Only A, C, and D are available | Require C and D | The response contains exactly C and D |
| FR-01 | Only A and B are available | In separate requests, require C or request three devices | Neither request returns preferred IDs |
| FR-02 | Only A and B are available | Request one device | No IDs are preferred because each group would contain just one device |
| FR-02, FR-03 | A–B has bandwidth 100 and A–C has bandwidth 80 | Request two devices, then add B–D with bandwidth 80 and repeat | The preference changes from A and B to A and C, leaving B and D connected |
| FR-03 | A and B share one switch, C and D share another | Request two devices, then exchange the switch assignments of B and C and repeat | The preference changes from A and B to A and C |
| FR-03 | Each device has its own switch. A and B are on NUMA node 0, C and D on node 1 | Request two devices, then swap the NUMA locations of B and D and repeat | The preference changes from A and B to A and D |
| FR-04 | The only direct link is C–D with bandwidth 100 | Request two devices | The recommendation is C and D, keeping the stronger pair in the requested group |
| FR-04 | All four devices have equivalent connectivity | Send the same request with available IDs in forward and reverse order | Both responses prefer A and B |
| FR-05 | The entire `topology` field is omitted | Request two devices | The response contains no preferred IDs |

### Workload scenarios

Use a single-container Pod that stays running. Set its resource limit to two units of
`example.com/dev`. Check the assigned paths with `kubectl exec <pod> -- sh -c 'ls -1 /dev/accel*'`.
Release all devices between scenarios.

| Requirement | Given | When | Then |
| --- | --- | --- | --- |
| FR-01 | A running Pod holds two devices in the baseline topology | Record its paths and start a second Pod requesting two devices | The second Pod starts with the two remaining paths. The Pods have no compute paths in common |
| FR-05 | Topology is omitted and all devices are free | Start the same two-device workload | The Pod starts with any two distinct configured compute paths |

## Limitations

- Topology preferences apply only in `native` mode and only within one node.
- A recommendation reserves no devices. Kubelet makes the final assignment, which can differ from
  the recommendation. Use the API response to verify preference order.


## References

- [Kubernetes Device Plugins](https://kubernetes.io/docs/concepts/extend-kubernetes/compute-storage-net/device-plugins/) — Roles of `GetPreferredAllocation` and `Allocate`.
- [Kubernetes Device Plugin API v1beta1](https://github.com/kubernetes/kubernetes/blob/master/staging/src/k8s.io/kubelet/pkg/apis/deviceplugin/v1beta1/api.proto) — Request and response fields.
