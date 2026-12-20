# Choose a device injection strategy

Run the same one-device Pod with three injection strategies. Use
`crictl inspect` to see how each request reaches the runtime, then verify
that the application can access its compute and control devices.

Keep the plugin in its default `native` mode throughout. The mode controls
what a Pod requests. The strategy controls how the device reaches the
container.

## Before you start

- Run the commands from the repository root in one Bash session. Use a
  disposable single-node cluster with a schedulable node and no existing
  `device-plugin` namespace. Cleanup deletes that namespace and its contents.
- For the runtime checks, open a second Bash session on the node. These
  examples use containerd and `sudo crictl` configured for the same CRI
  endpoint as kubelet. Run all `kubectl` commands in the original session.
- Make sure the node can run `device-plugin:dev` and `ubuntu:24.04`. The
  example maps simulated devices to `/dev/null`.
- For the CDI examples, the runtime must read Container Device Interface
  (CDI) specifications from `/var/run/cdi` and support the chosen method.
  For `cdi-cri`, use Kubernetes 1.31 or later for
  [stable CDI device name support](https://kubernetes.io/docs/concepts/extend-kubernetes/compute-storage-net/device-plugins/).
  You can skip either CDI example if your runtime lacks support.

## 1. Deploy the default strategy

The base deployment uses `native` injection. It passes device paths
directly to the runtime. The plugin also writes a CDI file on the node,
so the presence of that file alone does not tell you which strategy is active.

```bash
base=deployments/kustomize/base
pod=examples/dev-1-example.yaml
kubectl apply -k "$base"
```

## 2. Request one device

The [sample Pod](../../examples/dev-1-example.yaml) requests one device
with this limit. It does not set any CDI annotations or environment variables.

```yaml
resources:
  limits:
    example.com/dev: "1"
```

Define a helper so each run waits for the plugin rollout and creates
the same Pod. The node should report eight devices before the Pod starts.

```bash
start_device_example() {
  kubectl -n device-plugin rollout status daemonset/device-plugin --timeout=120s || return 1
  kubectl wait "$(kubectl get nodes -o name)" --for='jsonpath={.status.capacity.example\.com/dev}=8' --timeout=120s || return 1
  kubectl -n device-plugin create -f "$pod" || return 1
  kubectl -n device-plugin wait --for=condition=Ready pod/dev-pod-1 --timeout=120s
}

start_device_example
```

## 3. Verify the strategy and device paths

### Inspect the running container on the node

In the **node session**, define this helper once. It looks up the running
`app` container each time because recreating the Pod changes its container ID.

```bash
inspect_device_example() {
  local cid
  cid=$(sudo crictl ps -q --name '^app$' \
    --label io.kubernetes.pod.namespace=device-plugin \
    --label io.kubernetes.pod.name=dev-pod-1) || return 1
  sudo crictl inspect -o json "${cid:?No running app container found}"
}

inspect_device_example
```

Compare the request in `info.config` with the resulting device nodes in
`info.runtimeSpec.linux.devices`. For this sample, look for these fields
in the [containerd inspection output](https://github.com/containerd/containerd/blob/main/internal/cri/server/container_status.go).

| Strategy | Request in `info.config` | Example value |
| --- | --- | --- |
| `native` | `devices[].container_path` (or `containerPath`) | `/dev/compute-device001` and `/dev/control-device` |
| `cdi-annotation` | An annotation key starting with `cdi.k8s.io/` in `annotations` | `example.com/dev=device-000` |
| `cdi-cri` | `cdi_devices[].name` (or `cdiDevices[].name`) | `example.com/dev=device-000` |

For all three strategies, look for one `/dev/compute-device*` path and
`/dev/control-device` in `info.runtimeSpec.linux.devices[].path`. The
[base configuration](../../deployments/kustomize/base/configmap.yaml)
maps `device-000` to `/dev/compute-device001`. The assigned ID may vary.

The request fields identify the injection method. The runtime specification
shows which devices containerd configured. Other runtimes or versions may
omit these details. If a field is absent, use the container check below
to verify access.

### Check access from the workload

In the **original session**, read `DEVICE_STRATEGY` and check read and write
permissions on both device nodes.

```bash
check_device_example() {
  kubectl -n device-plugin exec dev-pod-1 -- sh -ec '
    printenv DEVICE_STRATEGY
    set -- /dev/compute-device*
    test "$#" -eq 1
    for path in "$1" /dev/control-device; do
      test -c "$path" && test -r "$path" && test -w "$path" || exit 1
      echo "$path"
    done
  '
}

check_device_example
```

Example output

```text
native
/dev/compute-device001
/dev/control-device
```

The compute device number may vary. Each run should show one compute
device and the same control device.

## 4. Try CDI with the same Pod

Recreate the Pod after each change so the runtime applies the new strategy
when it starts the container.

### CDI annotations

The [CDI overlay](../../deployments/kustomize/overlays/cdi/cdi.yaml) sets
`--device-strategy=cdi-annotation`. The runtime receives device names in
container annotations.

```bash
kubectl -n device-plugin delete -f "$pod" --ignore-not-found
kubectl apply -k deployments/kustomize/overlays/cdi
start_device_example && check_device_example
```

Expect `cdi-annotation` followed by the two paths. Before switching strategies,
run `inspect_device_example` again on the node. Find the qualified device
name under `info.config.annotations` and its matching compute path in the
runtime specification. This annotation belongs to the container configuration
and may be absent from the Pod's Kubernetes metadata.

### CDI through CRI

Use a strategic merge patch to pass device names through the Container
Runtime Interface (CRI). This changes the running DaemonSet only.

```bash
kubectl -n device-plugin delete -f "$pod" --ignore-not-found
kubectl -n device-plugin patch daemonset device-plugin --type=strategic --patch '
spec:
  template:
    spec:
      containers:
        - name: device-plugin
          args: ["--device-strategy=cdi-cri"]
'
start_device_example && check_device_example
```

Expect `cdi-cri` followed by the two paths. Run `inspect_device_example` on
the node again. Find the qualified name in the CRI device list and confirm
that the runtime specification includes the matching compute path.

If the Pod fails to start or a path is missing, inspect
`kubectl -n device-plugin describe pod dev-pod-1` and check that the runtime
supports the selected CDI method and reads the node's `/var/run/cdi` directory.

## 5. Clean up

All three runs use the same Kubernetes objects. The last command removes
the test namespace. The generated CDI file lives on the node outside the
namespace.

```bash
kubectl -n device-plugin delete -f "$pod" --ignore-not-found
kubectl delete -k "$base"
```
