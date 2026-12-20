# Native device allocation

## Summary

In `native` mode, each configured compute device provides one unit of a
Kubernetes extended resource. Operators choose the resource name, device
inventory and paths. Workloads request a quantity and receive the assigned
devices plus any common control devices.

## Motivation

A workload may need two accelerators and one control device to manage them.
Only the accelerators should count toward the request. Operators also need
to expose device paths that applications expect, even when the host uses
different names.

- **Goals** — Configure devices without rebuilding the plugin, allocate compute devices exclusively by ID and expose common control devices to every requesting container.
- **Non-Goals** — Discover hardware automatically or divide a compute device into shares.

## User Stories

- As an operator, I want to choose which host devices to advertise and where they appear in containers.
- As a workload author, I want to request a device count without knowing the node's device IDs or host paths.

## Functional Requirements

- **FR-01** — Use `native` mode by default. Advertise `<domain>/<resource.name>` on each plugin node, with one allocatable unit per healthy compute device.
- **FR-02** — Reject a configuration containing a null compute device or duplicate compute device IDs at startup.
- **FR-03** — For a request of N units, expose the N assigned compute devices and all configured control devices with read/write access at their configured container paths. Control devices consume no resource units.
- **FR-04** — An allocated compute device ID remains unavailable to other Pods until released. A Pod that needs more units than are free on any eligible node must wait for sufficient capacity.

## Workflow and Key APIs

The plugin reads `config.json` from the `device-config` ConfigMap at startup.
The [native plugin guide](../guides/native-plugin.md) uses these settings.

| Field | Operator choice | Example |
| --- | --- | --- |
| `domain` and `resource.name` | Resource key used in container limits | `lab.example.com/accelerator` |
| `resource.computeDevices` | One entry per allocatable device, each with a unique `id` | `accel-0`, `accel-1` |
| `resource.controlDevices` | Optional devices common to all allocations | One control device |
| `hostPath` and `containerPath` | Source on the node and destination inside the container for each entry | `/dev/null` mapped to `/dev/accel0` |

1. The plugin registers the resource and reports compute device IDs and health to kubelet through `ListAndWatch`.
2. The scheduler places the Pod on a node with enough free units. Kubelet chooses the device IDs. Without topology configuration, the plugin expresses no preference.
3. Kubelet calls `Allocate`. The plugin maps the assigned IDs to compute devices and includes the common control devices. The default injection strategy supplies the device paths directly.

## Acceptance Criteria

Use one test node with the two compute devices and one control device from
the guide. Run the allocation scenarios in order. Test invalid configurations
separately on a fresh deployment.

| Requirement | Given | When | Then |
| --- | --- | --- | --- |
| FR-01 | The plugin is running | Inspect node capacity | The node reports two units of `lab.example.com/accelerator` |
| FR-03 | Both units are free | Start a Pod requesting one unit | Its container sees `/dev/accelctl` and exactly one of `/dev/accel0` or `/dev/accel1` |
| FR-04 | The first Pod is running | Create a second Pod requesting two units | The second Pod stays Pending with an insufficient resource event |
| FR-03, FR-04 | The second Pod is waiting | Delete the first Pod | The second Pod starts and sees both compute paths and one control path |
| FR-02 | Two entries have the same ID or one entry is null | Deploy the plugin | The plugin fails to start and its logs identify the invalid entry |

## Limitations

- The plugin reads the inventory at startup. After changing the ConfigMap, restart the plugin Pods to load the new configuration.
