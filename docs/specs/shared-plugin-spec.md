# Shared device allocation

## Summary

In `share` mode, several Pods can use the same compute device at the same time. The operator sets
how many shares each device provides. A Pod requests shares through a Kubernetes resource limit.

## Motivation

In native mode, a Pod that requests one device occupies it even when the workload uses little of its
capacity. For workloads that can safely use a device concurrently, sharing lets more Pods run on the
same node.

- **Goals** — Let operators limit concurrent allocations per device and let users request shared
  access by name.
- **Non-Goals** — Partition device memory, enforce fair execution time or guarantee throughput.

## User Stories

- As a cluster operator, I want to set the number of shares per device so I can control how many
  workloads can use it concurrently.
- As a workload author, I want to request shared access and use the device through its usual path
  inside my container.

## Functional Requirements

- **FR-01** — When an operator selects `share` mode, the node advertises
  `<domain>/shared-<resource.name>` in place of the native resource `<domain>/<resource.name>`. The
  default mode is `native`.
- **FR-02** — Each healthy compute device provides four allocatable shares by default. Operators can
  set a uniform share count for all compute devices. If the count is zero or negative, the plugin
  fails to start and reports that the share count must be greater than zero.
- **FR-03** — A container requesting shares receives read/write access to the compute devices
  backing its shares and all configured control devices. Containers sharing the same compute device
  can use it concurrently at the same configured path.
- **FR-04** — Each requested unit consumes one share. A Pod waits if no eligible node has enough
  free shares. Once a running Pod releases its shares, waiting Pods can use them.

## Workflow and Key APIs

This example configures one compute device with two shares and a common control device. Use
`/dev/null` as the host path for both simulated devices.

| Setting | Operator choice | Example |
| --- | --- | --- |
| `--plugin-mode` or `PLUGIN_MODE` | Enable shared allocation | `share` |
| `--share-number` or `SHARE_NUMBER` | Shares per compute device (positive integer, default 4) | `2` |
| `domain` and `resource.name` in `config.json` | Set the domain and base name. The plugin adds the `shared-` prefix | `example.com` and `dev` produce `example.com/shared-dev` |
| `containerPath` for each compute and control device | Choose the paths applications use | `/dev/compute-device001` and `/dev/control-device` |

1. Deploy the plugin with the settings above. Check `Allocatable` in
   `kubectl describe node <node-name>` for 2 units of `example.com/shared-dev`.
2. Set the shared resource limit on each container that needs access. The following limit requests
   one share.

   ```yaml
   resources:
     limits:
       example.com/shared-dev: 1
   ```

3. Start two Pods requesting one share each. Both applications can open the same compute and control
   paths. A third Pod requesting one share waits until one of the running Pods releases its share.

## Acceptance Criteria

Use a single test node with no other device plugins or workloads requesting these resources. Run the
configuration scenarios independently. After each deployment, check `Allocatable` in
`kubectl describe node <node-name>`.

| Requirement | Given | When | Then |
| --- | --- | --- | --- |
| FR-01 | The domain is `example.com`, the resource name is `dev`, and eight compute devices are healthy | Deploy without a mode setting | The node offers 8 units of `example.com/dev` and no shares of `example.com/shared-dev` |
| FR-01, FR-02 | The same eight devices are healthy | Deploy with `--plugin-mode=share` and leave both `--share-number` and `SHARE_NUMBER` unset | The node offers 32 units of `example.com/shared-dev` and no units of `example.com/dev` |
| FR-02 | The plugin runs in `share` mode with eight healthy devices and no `--share-number` flag | Set `SHARE_NUMBER=2` and redeploy | The node offers 16 units of `example.com/shared-dev` |
| FR-02 | A valid `share` configuration with `SHARE_NUMBER` unset | Start the plugin separately with `--share-number=0` and `--share-number=-1` | Both starts fail. The plugin logs identify `--share-number` and state that its value must be greater than zero |
| FR-02 | A valid `share` configuration without the `--share-number` flag | Start the plugin separately with `SHARE_NUMBER=0` and `SHARE_NUMBER=-1` | Both starts fail. The plugin logs state that the share count must be greater than zero |

For the following scenarios, use the one-device configuration above with `--share-number=2`. Run the
scenarios in order. Each Pod requests one share in the `k8s` namespace. Check scheduling events with
`kubectl -n k8s describe pod <pod>`. For each expected path, verify that
`kubectl -n k8s exec <pod> -- sh -c 'test -c "$1" && test -r "$1" && test -w "$1"' sh <path>` exits
successfully.

| Requirement | Given | When | Then |
| --- | --- | --- | --- |
| FR-02, FR-03 | Both shares are free | Confirm the node offers 2 units of `example.com/shared-dev`, then start `share-a` and `share-b` | Both Pods run concurrently and each has read/write access to `/dev/compute-device001` and `/dev/control-device` |
| FR-04 | Both Pods are running | Create `share-c` | `share-c` stays Pending with an `Insufficient example.com/shared-dev` scheduling event |
| FR-03, FR-04 | `share-c` is waiting | Delete `share-a` | `share-b` keeps running. `share-c` starts with read/write access to the same compute and control paths |

## Limitations

- A share grants access to a device. Two shares can map to the same device, so requesting two shares
  does not guarantee two distinct device paths.
- Share mode provides no topology preference. Kubelet chooses which shares a container receives.
