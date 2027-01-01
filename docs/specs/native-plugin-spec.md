# Native device allocation

## Summary

In `native` mode, each healthy compute device in the configuration provides one unit of a Kubernetes
extended resource. Operators choose the resource name, device inventory and paths. Workloads request
a quantity and receive the assigned devices plus any common control devices.

## Motivation

A workload may need two accelerators and one control device to manage them. Only the accelerators
should count toward the request. Operators also need to expose device paths that applications
expect, even when the host uses different names.

- **Goals** — Configure devices without rebuilding the plugin, allocate compute devices exclusively
  by ID and expose common control devices to every requesting container.
- **Non-Goals** — Discover hardware automatically or divide a compute device into shares.

## User Stories

- As an operator, I want to choose which host devices to advertise and where they appear in
  containers.
- As a workload author, I want to request a device count without knowing the node's device IDs or
  host paths.

## Functional Requirements

- **FR-01** — When an operator omits the plugin mode or selects `native`, each node running the
  plugin shows `<domain>/<resource.name>` with one allocatable unit per healthy compute device.
- **FR-02** — If an operator supplies a null compute device entry or duplicate compute device IDs,
  the plugin fails to start and its logs identify the offending entries.
- **FR-03** — When a container requests N units, it receives read/write access to exactly N compute
  devices and all configured control devices at their configured container paths. Control devices
  require no additional units.
- **FR-04** — While a Pod holds a compute device, no other Pod on that node can receive the same
  device ID. If no eligible node has enough free units, the requesting Pod waits until sufficient
  units become available.

## Workflow and Key APIs

Configure `config.json` in the `device-config` ConfigMap. Leave the mode unset or select `native`
with `--plugin-mode=native` or `PLUGIN_MODE=native`. The following example configures two compute
devices and one control device.

| Field | Operator choice | Example |
| --- | --- | --- |
| `domain` and `resource.name` | Resource key used in container limits | `lab.example.com/accelerator` |
| `resource.computeDevices` | One entry per allocatable device, each with a unique `id` | `accel-0`, `accel-1` |
| `resource.controlDevices` | Optional devices common to all allocations | One control device |
| `hostPath` and `containerPath` | Source on the node and destination inside the container for each entry | `/dev/null` mapped to `/dev/accel0` |

1. Deploy the plugin and check the resource name and quantity under `Allocatable` in
   `kubectl describe node <node-name>`.
2. Set the resource limit on each container that needs devices. For example, the following container
   requests one accelerator without specifying a device ID or a separate control device.

   ```yaml
   resources:
     limits:
       lab.example.com/accelerator: 1
   ```

3. Once the Pod starts, the application can open either `/dev/accel0` or `/dev/accel1` and the
   common `/dev/accelctl` path. If capacity is insufficient, check the Pod's scheduling events.
   Deleting a Pod releases its units for other workloads.

## Acceptance Criteria

Use one test node and deploy the plugin in the `k8s` namespace. Set `domain` to `lab.example.com`
and `resource.name` to `accelerator`. Map `accel-0` and `accel-1` to `/dev/accel0` and `/dev/accel1`
respectively, and the control device to `/dev/accelctl`. Use `/dev/null` as the host path for all
three simulated devices. Use single-container Pods that stay running and request only
`lab.example.com/accelerator`. Run the Pod scenarios in order, starting with both units free. Test
each invalid configuration on a fresh deployment.

Check paths with `kubectl exec <pod> -- ls -l /dev`. For each expected device, verify that
`kubectl exec <pod> -- sh -c 'test -c "$1" && test -r "$1" && test -w "$1"' sh <path>` exits
successfully. Check scheduling events with `kubectl describe pod <pod>`.

| Requirement | Given | When | Then |
| --- | --- | --- | --- |
| FR-01 | Two compute devices and one control device are configured | Deploy once with no mode set and again with `--plugin-mode=native`. Check `kubectl describe node <node-name>` after each rollout | Both `Capacity` and `Allocatable` show 2 units of `lab.example.com/accelerator` in each run |
| FR-02 | The second compute device entry is `null` | Deploy and inspect `kubectl -n k8s logs <plugin-pod>` | Startup fails and the log identifies `computeDevices[1]` as null |
| FR-02 | Both compute devices have ID `accel-0` | Deploy and inspect `kubectl -n k8s logs <plugin-pod>` | Startup fails and the log identifies the duplicate ID and both entry indices |
| FR-03 | Both units are free | Start Pod A requesting one unit | A has read/write access to `/dev/accelctl` and exactly one of `/dev/accel0` or `/dev/accel1` |
| FR-03, FR-04 | A is running | Start Pod B requesting one unit and compare both containers | A and B run concurrently with different compute paths. Each has read/write access to its own compute path and the common control path |
| FR-04 | A and B are running | Delete B, wait for it to terminate, then create Pod C requesting two units | C stays Pending with an `Insufficient lab.example.com/accelerator` scheduling event |
| FR-03, FR-04 | C is waiting and A holds one unit | Delete A | C starts with read/write access to `/dev/accel0`, `/dev/accel1`, and `/dev/accelctl` for its two requested units |

## Limitations

- The plugin reads the inventory at startup. After changing the ConfigMap, restart the plugin Pods
  to load the new configuration.
