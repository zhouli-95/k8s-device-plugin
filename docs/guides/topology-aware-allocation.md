# Configure topology-aware allocation

Use the `topology-2fc4` overlay to see how the native plugin keeps a
four-device workload within a fully connected group. First request four
devices on an idle node. Then occupy one device and repeat the same request.

## Before you start

- Run the commands from the repository root in one Bash session with
  `kubectl` configured for a disposable, single-node test cluster.
- Start with a schedulable node, no existing `device-plugin` namespace and
  no competing device workloads. The overlay creates the namespace and runs
  the plugin in native mode. Cleanup deletes that namespace.
- Make `device-plugin:dev` available on the node and ensure it can run
  `ubuntu:24.04`. The example maps host `/dev/null` to simulated devices.

## 1. Deploy the topology overlay

Each overlay includes the base DaemonSet and a ConfigMap for eight devices.
Choose one per experiment. The steps below use the first one.

| Overlay | Topology |
| --- | --- |
| [topology-2fc4](../../deployments/kustomize/overlays/topology-2fc4/configmap.yaml) | Two fully connected groups of four devices, one per NUMA node |
| [topology-cube](../../deployments/kustomize/overlays/topology-cube/configmap.yaml) | Eight devices connected along the edges of a cube |
| [topology-2cpu4sw](../../deployments/kustomize/overlays/topology-2cpu4sw/configmap.yaml) | Two PCIe root groups with two leaf switches each, using only northbound topology |

```bash
overlay=deployments/kustomize/overlays/topology-2fc4
kubectl apply -k "$overlay"
kubectl -n device-plugin rollout status daemonset/device-plugin
kubectl get nodes -o custom-columns='NODE:.metadata.name,DEVICES:.status.allocatable.example\.com/dev'
```

Wait for the node to report `8` in the `DEVICES` column. In the ConfigMap,
`topology.northbound.deviceLocations` associates each device ID with an
index, NUMA node and PCIe path. `topology.southbound.links` connects pairs
by index. Container paths start at 001 while indices start at 0.

| NUMA node | Indices | Container paths |
| --- | --- | --- |
| 0 | 0–3 | `/dev/compute-device001` through `004` |
| 1 | 4–7 | `/dev/compute-device005` through `008` |

## 2. Request four devices

Save the Pod manifest so you can repeat the request unchanged. Kubernetes
uses the limit as the request for this extended resource.

```bash
workdir=$(mktemp -d)
cat > "$workdir/topology-demo.yaml" <<'YAML'
apiVersion: v1
kind: Pod
metadata:
  name: topology-demo
  namespace: device-plugin
spec:
  restartPolicy: Never
  containers:
    - name: demo
      image: ubuntu:24.04
      command: ["sleep", "3600"]
      resources:
        limits:
          example.com/dev: 4
YAML

kubectl create -f "$workdir/topology-demo.yaml"
kubectl -n device-plugin wait --for=condition=Ready pod/topology-demo --timeout=120s
```

## 3. Verify the result

```bash
kubectl -n device-plugin exec topology-demo -- sh -c 'ls -1 /dev/compute-device*'
```

Expected output

```text
/dev/compute-device001
/dev/compute-device002
/dev/compute-device003
/dev/compute-device004
```

The allocator adds the scores of all pairs within the selected devices
and all pairs within the remaining devices. Each link contributes
`bandwidth × count = 64 × 1` points on top of the PCIe and NUMA score.
Keeping both groups intact preserves all six links in each group.
Both groups score equally, so the plugin recommends the lower indices first.

## 4. Occupy one device and repeat the request

Release the four devices. Create a second Pod that holds one device and
check which device it received before continuing.

```bash
kubectl delete -f "$workdir/topology-demo.yaml"

cat > "$workdir/topology-holder.yaml" <<'YAML'
apiVersion: v1
kind: Pod
metadata:
  name: topology-holder
  namespace: device-plugin
spec:
  restartPolicy: Never
  containers:
    - name: demo
      image: ubuntu:24.04
      command: ["sleep", "3600"]
      resources:
        limits:
          example.com/dev: 1
YAML

kubectl create -f "$workdir/topology-holder.yaml"
kubectl -n device-plugin wait --for=condition=Ready pod/topology-holder --timeout=120s
kubectl -n device-plugin exec topology-holder -- sh -c 'ls -1 /dev/compute-device*'
```

With `/dev/compute-device001` held by `topology-holder`, only three devices
remain free in the first group. Leave the holder running and recreate the
original Pod.

```bash
kubectl create -f "$workdir/topology-demo.yaml"
kubectl -n device-plugin wait --for=condition=Ready pod/topology-demo --timeout=120s
kubectl -n device-plugin exec topology-demo -- sh -c 'ls -1 /dev/compute-device*'
```

The second group can still satisfy the entire request. Expect these paths
if kubelet follows the recommendation.

```text
/dev/compute-device005
/dev/compute-device006
/dev/compute-device007
/dev/compute-device008
```

## 5. Clean up

The last command deletes the test namespace and everything in it.

```bash
kubectl delete -f "$workdir/topology-demo.yaml" -f "$workdir/topology-holder.yaml" --ignore-not-found
rm -f "$workdir/topology-demo.yaml" "$workdir/topology-holder.yaml"
rmdir "$workdir"
kubectl delete -k "$overlay"
```