# Device plugin management framework

## Summary

Plugin developers provide the device management logic. The framework starts the plugin, registers
its device service with kubelet, restores service after an interruption, and releases resources when
the process exits. New plugins follow the same startup and recovery procedures as the built-in
`native` and `share` plugins.

## Motivation

Developers currently have to change the manager to add a mode. Operators can also encounter
startup failures when kubelet is unavailable. After a kubelet restart, a node may stop offering
devices even though the plugin process is running and the devices are healthy.

- **Goals** — Let developers add plugins without changing the manager or handling kubelet
  registration and recovery themselves. Let operators start the plugin and kubelet in either order
  and restart kubelet without manual intervention.
- **Non-Goals** — Each plugin defines how to discover devices, assess their health, allocate them,
  and inject them into containers. These decisions are outside the framework's scope.

## User Stories

- As a plugin developer, I want to implement the device management interface and declare a mode so
  that the framework can handle startup, registration, recovery, and shutdown for my plugin.
- As an operator, I want to select a plugin through existing startup options and use startup errors
  to diagnose configuration problems.
- As an operator, I want the node to resume reporting resources automatically after kubelet restarts
  so that new Pods can request devices without a DaemonSet rollout.

## Functional Requirements

- **FR-01 Adding a plugin** — Developers can add a mode by declaring its name, providing device
  management capabilities, and rebuilding the binary. The new mode inherits startup, registration,
  recovery, and shutdown support without changes to the manager or existing modes.
- **FR-02 Mode selection** — Operators can select one available mode through `--plugin-mode` or
  `PLUGIN_MODE`. The built-in modes are `native` and `share`. Omitting the mode has the same effect
  as explicitly selecting `native`.
- **FR-03 Startup and resource reporting** — When kubelet is available, operators can see the
  selected plugin's resource name and allocatable quantity on the node after starting the plugin.
  The allocatable quantity updates as the plugin reports changes in device health.
- **FR-04 Startup errors** — An unknown mode, invalid configuration, plugin initialization failure,
  or service path conflict causes the program to exit with a nonzero status and report the specific
  cause. Existing services and files remain intact. Operators can restart the program immediately
  after correcting the problem.
- **FR-05 Waiting for kubelet** — The plugin process stays running if it starts before kubelet or if
  kubelet temporarily rejects registration. Operators can see the cause of the failure and retry
  activity in the logs. The node automatically reports the expected resource once kubelet becomes
  available.
- **FR-06 Automatic service recovery** — After one or more consecutive kubelet restarts or loss of
  the plugin's service endpoint, the node automatically resumes reporting an allocatable quantity
  that reflects the plugin's current device health reports. The plugin Pod UID and container restart
  count remain unchanged. New Pods can request devices under the original resource name.
- **FR-07 Shutdown and restart** — Operators can stop the plugin with SIGINT or SIGTERM while it is
  waiting for kubelet or serving requests. Other device services remain unaffected, and operators
  can restart the plugin with the same configuration.

## Workflow and Key APIs

### Plugin integration

Choose a unique, nonempty mode name. Provide the following capabilities through the
`Plugin` interface and the Kubernetes v1beta1 `DevicePluginServer` API.

| Developer responsibility | Contract |
| --- | --- |
| Resource identity | `Name()` supplies the resource name within the configured domain. |
| Device lifecycle | `Start()` prepares devices or reports an initialization error. `Stop()` releases resources held by the plugin. |
| Device reporting | `ListAndWatch` provides a complete inventory with stable IDs and current health on each new connection, followed by updates. |
| Allocation | `Allocate` supplies the container settings for the assigned devices. `GetDevicePluginOptions` describes the plugin's optional capabilities. |

Include the new mode in the build. The framework handles registration and recovery for every
mode. Developers can verify integration by selecting the mode and requesting its resource in a Pod.

### Plugin selection and startup

Set `--plugin-mode` or `PLUGIN_MODE` when starting the plugin. The mode selects the device provider.
Workloads request the resource by its full name. For example, with domain `lab.example.com`
and configured resource name `accel`, the following settings select the built-in modes.

| Startup setting | Resource key for workloads |
| --- | --- |
| Neither option set, or `--plugin-mode=native` | `lab.example.com/accel` |
| `PLUGIN_MODE=share` | `lab.example.com/shared-accel` |

If the program exits during startup, check the diagnostic, correct the configuration or resolve
the reported conflict, and start the program again. If kubelet is temporarily unavailable, leave
the process running and follow the retry messages in its logs.

### Resource reporting

Check `Allocatable` in `kubectl describe node <node-name>` for the resource and its current
healthy quantity. To request one unit in native mode, set the following container limit.

```yaml
resources:
  limits:
    lab.example.com/accel: 1
```

For another mode, use the resource key shown on the node. Check the Pod's status and scheduling
events with `kubectl describe pod <workload-pod>`.

### Service recovery

After kubelet becomes available again or the plugin endpoint is lost, leave the plugin running.
Check that the node reflects the latest device health and create a new Pod with the original
resource request. For a DaemonSet deployment, compare the plugin Pod's `metadata.uid` and the
plugin container's `restartCount` before and after the interruption using
`kubectl get pod <plugin-pod> -n <namespace> -o yaml`.

### Shutdown and restart

For a standalone process, send SIGINT or SIGTERM and wait for it to exit. Start it again with
the same configuration and check the node's resources once kubelet is available.

## Acceptance Criteria

### Test setup

Run each case independently on a dedicated, schedulable node with no competing device workloads.
Use single-container Pods that target this node, request one unit of the resource under test, and
stay running. Remove test workloads between runs. Use the observations described above.

Use the built-in `native` plugin for the lifecycle scenarios. Set `domain` to `lab.example.com`
and `resource.name` to `accel`. Configure two healthy compute devices with IDs `accel-0` and
`accel-1`. For simulated devices, map the host path `/dev/null` to container paths `/dev/accel0`
and `/dev/accel1`, respectively. Expect 2 units of `lab.example.com/accel` under `Allocatable`.
Only the mode selection check uses `share`.

Run process tests directly on the node without automatic restarts. Capture the PID, exit status,
and terminal output. Use a DaemonSet for the Pod recovery tests. For each asynchronous check,
allow 120 seconds from the action or from restoration of the prerequisite service. Fail the check
if the expected result does not appear within that window. This is a test timeout.

### Startup and resource reporting

| Requirement | Given | When | Then |
| --- | --- | --- | --- |
| FR-02 | Both built-in modes are available | Start separately with neither mode option set, with `--plugin-mode=native`, and with `PLUGIN_MODE=share` plus `--share-number=2` | The first two runs report 2 units of `lab.example.com/accel` each. The third reports 4 units of `lab.example.com/shared-accel` |
| FR-03 | kubelet is available | Start the native plugin and create a Pod requesting one unit of `lab.example.com/accel` | The node reports 2 allocatable units and the Pod reaches Running |
| FR-03 | The native plugin reports two healthy devices and no workloads hold devices | Remove one compute device from the configuration and restart the plugin | The node reports 1 allocatable unit under the same resource name |

### Startup errors and temporary unavailability

| Requirement | Given | When | Then |
| --- | --- | --- | --- |
| FR-04 | A standalone process starts successfully with the baseline configuration | In separate runs, select an unknown mode or supply malformed JSON. Correct each error and restart | Each failure produces a nonzero exit status and a diagnostic identifying the cause. Each corrected run reports the expected resource |
| FR-04 | A running instance owns the service path or a regular file with known contents occupies it | Start another instance at that path | The new process exits with a nonzero status and reports a conflict. The original service still supplies a new Pod, or the file contents remain unchanged |
| FR-05 | kubelet is stopped | Start the standalone plugin, observe two retries, then start kubelet | The logs identify the connection failure and retries. The PID remains unchanged and the node reports the expected resource |
| FR-05 | An isolated test double for the kubelet registration API returns `Unavailable` on its first two requests and accepts subsequent requests | Start the standalone plugin against the test service | The logs identify the rejection and retries. The test service receives a successful registration from the same running process |

### Recovery and shutdown

| Requirement | Given | When | Then |
| --- | --- | --- | --- |
| FR-06 | The native plugin runs as a DaemonSet | Restart kubelet once and create a new workload | The plugin Pod UID and restart count stay unchanged. The node reports 2 units of `lab.example.com/accel` and the workload reaches Running |
| FR-06 | The native plugin runs as a DaemonSet | Restart kubelet twice without waiting for recovery between restarts. Create a new workload after the second restart | The plugin Pod UID and restart count stay unchanged. The node reports 2 units of `lab.example.com/accel` and the workload reaches Running |
| FR-06 | The native plugin runs as a DaemonSet and kubelet stays running | Remove only `/var/lib/kubelet/device-plugins/accel-device-plugin.sock`. Once the socket reappears, open a fresh gRPC connection to that path with a v1beta1 device plugin client, call `GetDevicePluginOptions`, and create a new workload | The socket reappears and the call succeeds over the new connection. The plugin Pod UID and restart count stay unchanged. The node reports 2 units of `lab.example.com/accel` and the workload reaches Running |
| FR-07 | A standalone plugin and an unrelated device service use separate paths | Test SIGINT and SIGTERM separately while waiting for kubelet and while serving. Restart the plugin with its original configuration and restore kubelet if needed | The original process exits. The other service remains running and can supply a new Pod when kubelet is available. The restarted plugin reports its expected resource |

### Additional checks when applicable

The native lifecycle scenarios do not require a custom plugin. Run the following checks when
integrating a new mode or when a plugin supports the indicated test conditions. Changing the
configured inventory and restarting the plugin does not verify live health updates.

| Requirement | Given | When | Then |
| --- | --- | --- | --- |
| FR-01 | A new mode is included in the build with a known resource name and quantity | Select the mode, start a workload, delete it, restart kubelet, and recreate the workload | The expected resource and quantity appear both times. Both workloads reach Running without manual registration or a plugin restart |
| FR-03, FR-06 | A plugin exposes two devices and supports changing their reported health | Mark one device unhealthy and then healthy, waiting for each update. Repeat the unhealthy transition while kubelet is stopped and restart kubelet | The allocatable quantity changes from 2 to 1 and back to 2 during normal operation. After recovery it is 1 without another health change |
| FR-04 | A plugin has a documented initialization prerequisite | Start with valid configuration but withhold that prerequisite, then restore it and restart | The first run exits with a nonzero status and identifies the cause. The second reports the expected resource |

## Limitations

- Each process runs one mode and advertises one resource. Adding a mode requires rebuilding
  the binary.
- Automatic recovery requires access to the host's device plugin directory. Resource availability
  may temporarily drop during a kubelet restart. Node updates and Pod scheduling can take
  additional time after registration.

## References

- [Kubernetes device plugins and kubelet restart handling](https://kubernetes.io/docs/concepts/extend-kubernetes/compute-storage-net/device-plugins/#handling-kubelet-restarts)
- [Kubernetes v1.32.3 device plugin v1beta1 API](https://github.com/kubernetes/kubernetes/blob/v1.32.3/staging/src/k8s.io/kubelet/pkg/apis/deviceplugin/v1beta1/api.proto)
