# Device injection strategies

## Summary

The `--device-strategy` option controls how allocated devices become available inside a container.
Operators can change the injection mechanism without changing the resource request in the Pod.

## Motivation

Some runtimes accept device paths directly. Others can resolve device names through the Container
Device Interface (CDI). A workload should be able to open the same configured paths with either
mechanism.

- **Goals** — Support direct injection and two ways to request CDI devices. Let users verify the
  active strategy inside the container.
- **Non-Goals** — Select devices, change how many units a node advertises or enable CDI in the
  container runtime.

## User Stories

- As a cluster operator, I want to choose an injection method supported by my runtime.
- As a workload author, I want to keep the same Pod manifest and device paths when the operator
  changes strategies.

## Functional Requirements

- **FR-01** — Operators can select `native`, `cdi-annotation`, or `cdi-cri` using
  `--device-strategy` or the plugin's `DEVICE_STRATEGY` environment variable. With neither option
  set, new workloads use `native` injection.
- **FR-02** — In both `native` and `share` plugin modes, requesting containers have read/write
  access to the assigned compute devices and all configured control devices at their configured
  container paths under every supported strategy.
- **FR-03** — Workload authors can read `DEVICE_STRATEGY` inside the requesting container to
  identify the selected injection strategy.
- **FR-04** — When operators change only the injection strategy, the node retains the same resource
  name and capacity. New Pods can use the same resource request without changes.

## Workflow and Key APIs

Use `--plugin-mode` to choose whether a resource unit represents a device or a share. Select the
injection strategy independently. For example, `--plugin-mode=share --device-strategy=native` gives
workloads shared access through direct device injection.

| Strategy | How devices are requested | Required support |
| --- | --- | --- |
| `native` (default) | Direct device paths | A runtime that accepts device mappings |
| `cdi-annotation` | CDI device names in container annotations | A runtime that supports CDI annotations |
| `cdi-cri` | CDI device names through the Container Runtime Interface (CRI) | A kubelet and runtime that support CDI device names through CRI |

1. Set the strategy on the plugin, for example with `--device-strategy=cdi-cri` or
   `DEVICE_STRATEGY=cdi-cri`. Wait for the plugin rollout to finish.
2. Request the resource advertised by the selected mode in the workload container's
   `resources.limits`. For example, request one device in `native` mode with the following limit.

   ```yaml
   resources:
     limits:
       example.com/dev: 1
   ```

3. Start the Pod and check `DEVICE_STRATEGY` and the configured device paths inside the container.
   To try another strategy, change the plugin setting and recreate the Pod with the same manifest.

## Acceptance Criteria

Use one test node that supports all three strategies. Set `domain` to `example.com` and
`resource.name` to `dev`. Configure eight healthy compute devices with unique IDs and container
paths `/dev/compute-device001` through `/dev/compute-device008`, plus one control device at
`/dev/control-device`. Use `/dev/null` as the host path for each simulated device.

Run every scenario separately for each mode using the following settings.

| Plugin settings | Resource key in container limits | Expected node capacity |
| --- | --- | --- |
| `--plugin-mode=native` | `example.com/dev` | 8 |
| `--plugin-mode=share --share-number=2` | `example.com/shared-dev` | 16 |

After each rollout, recreate a single-container Pod requesting one unit of the corresponding
resource. Use a container that stays running and provides a shell. Leave CDI annotations and
`DEVICE_STRATEGY` unset in the workload. Read the strategy with
`kubectl exec <pod> -- printenv DEVICE_STRATEGY`.

| Requirement | Given | When | Then |
| --- | --- | --- | --- |
| FR-01, FR-03 | Neither strategy option is set on the plugin | Start the Pod and read the strategy | The container reports `native` |
| FR-01, FR-03 | The plugin's `DEVICE_STRATEGY` is unset | Set `--device-strategy` to `native`, `cdi-annotation`, and `cdi-cri` in separate runs | In each run, the container reports the exact flag value |
| FR-01, FR-03 | The plugin has no `--device-strategy` flag | Set the plugin's `DEVICE_STRATEGY` to `native`, `cdi-annotation`, and `cdi-cri` in separate runs | In each run, the container reports the exact value set on the plugin |
| FR-02 | The Pod requests one unit | Run the device access check below for each strategy | The check succeeds for exactly one configured compute device and the control device |
| FR-04 | The node reports the expected resource and capacity for the mode | Change only the strategy, check `Capacity` with `kubectl describe node <node-name>` after each rollout, and recreate the Pod | The resource key and capacity match the mode's row above. The unchanged Pod reaches Running |

Set `POD` to the test Pod name and run this check. It must exit successfully.

```sh
kubectl exec "$POD" -- sh -ec '
  set -- /dev/compute-device*
  test "$#" -eq 1
  case "$1" in
    /dev/compute-device00[1-8]) ;;
    *) exit 1 ;;
  esac
  for path in "$1" /dev/control-device; do
    test -c "$path"
    test -r "$path"
    test -w "$path"
  done
'
```

## Limitations

- CDI injection requires a runtime that can read the generated specification and process the
  selected request format. The plugin does not retry with direct injection if CDI fails.

## References

- [Kubernetes device plugins](https://kubernetes.io/docs/concepts/extend-kubernetes/compute-storage-net/device-plugins/) describes the allocation response and support for CDI device names.
