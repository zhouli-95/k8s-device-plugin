# Configure and allocate native devices

Advertise two simulated accelerators as `lab.example.com/accelerator`.
Start a Pod that uses one accelerator, then request both in a second Pod.
You will see how Kubernetes accounts for compute devices and why a common
control device needs no separate request.

## Before you start

- Run the commands from the repository root in one Bash session. Use a
  disposable single-node cluster with a schedulable node and no existing
  `device-plugin` namespace. Cleanup deletes the namespace and its contents.
- Make sure the node can run `device-plugin:dev` and `ubuntu:24.04`.
- Use the default `native` plugin mode and injection strategy. No physical
  accelerators are required.

## 1. Configure the device inventory

The [base ConfigMap](../../deployments/kustomize/base/configmap.yaml)
defines eight `example.com/dev` devices. Copy the base deployment and
replace only the copy's `config.json` to try a different inventory.

```bash
workdir=$(mktemp -d)
cp -R deployments/kustomize/base "$workdir/base"

cat > "$workdir/base/configmap.yaml" <<'YAML'
apiVersion: v1
kind: ConfigMap
metadata:
  name: device-config
data:
  config.json: |
    {
      "domain": "lab.example.com",
      "resource": {
        "name": "accelerator",
        "controlDevices": [
          {
            "hostPath": "/dev/null",
            "containerPath": "/dev/accelctl"
          }
        ],
        "computeDevices": [
          {
            "id": "accel-0",
            "hostPath": "/dev/null",
            "containerPath": "/dev/accel0"
          },
          {
            "id": "accel-1",
            "hostPath": "/dev/null",
            "containerPath": "/dev/accel1"
          }
        ]
      }
    }
YAML
```

| To change | Edit |
| --- | --- |
| Resource requested by Pods | Combine `domain` and `resource.name` as `lab.example.com/accelerator`. Use the same key in Pod limits. |
| Number of devices per node | Add or remove `computeDevices` entries. Give each a unique `id` and container path. |
| Device visible to every requesting container | Add an entry to `controlDevices`. Omit the list if no control device is needed. |
| Device mapping | Set `hostPath` to the device on the node and `containerPath` to the path the application opens. |

All three paths use `/dev/null` for this exercise. For real hardware, map
each compute ID to a distinct device on the node.

Deploy the copy and wait for the two units to appear.

```bash
kubectl apply -k "$workdir/base"
kubectl -n device-plugin rollout status daemonset/device-plugin --timeout=120s
node=$(kubectl get nodes -o name)
kubectl wait "$node" --for='jsonpath={.status.allocatable.lab\.example\.com/accelerator}=2' --timeout=120s
kubectl get "$node" -o jsonpath='{.status.capacity.lab\.example\.com/accelerator}{"\n"}'
```

Expect `2`. Only the compute devices contribute to capacity.

## 2. Request one device

Set the resource limit to one. Kubernetes uses that limit as the request.
The Pod does not need to name a device ID or specify a host path.

```bash
cat > "$workdir/one.yaml" <<'YAML'
apiVersion: v1
kind: Pod
metadata:
  name: one
  namespace: device-plugin
spec:
  terminationGracePeriodSeconds: 0
  containers:
    - name: app
      image: ubuntu:24.04
      command: ["sleep", "3600"]
      resources:
        limits:
          lab.example.com/accelerator: 1
YAML

kubectl create -f "$workdir/one.yaml"
kubectl -n device-plugin wait --for=condition=Ready pod/one --timeout=120s
```

## 3. Verify the device paths

```bash
kubectl -n device-plugin exec one -- sh -c 'ls -1 /dev/accel*'
```

Example output

```text
/dev/accel0
/dev/accelctl
```

You may see `/dev/accel1` instead of `/dev/accel0`. Either result is valid.
The container gets one compute device and the common control device.

## 4. Request both devices

Leave `one` running and create a second Pod that needs both accelerators.

```bash
cat > "$workdir/two.yaml" <<'YAML'
apiVersion: v1
kind: Pod
metadata:
  name: two
  namespace: device-plugin
spec:
  terminationGracePeriodSeconds: 0
  containers:
    - name: app
      image: ubuntu:24.04
      command: ["sleep", "3600"]
      resources:
        limits:
          lab.example.com/accelerator: 2
YAML

kubectl create -f "$workdir/two.yaml"
kubectl -n device-plugin wait --for=condition=PodScheduled=False pod/two --timeout=60s
kubectl -n device-plugin describe pod two
```

Look for `Pending` and an event containing
`Insufficient lab.example.com/accelerator`. The node still reports two
allocatable units, but only one is free.

Delete the first Pod to release its device. The waiting Pod can now start.

```bash
kubectl delete -f "$workdir/one.yaml"
kubectl -n device-plugin wait --for=condition=Ready pod/two --timeout=120s
kubectl -n device-plugin exec two -- sh -c 'ls -1 /dev/accel*'
```

Expected output

```text
/dev/accel0
/dev/accel1
/dev/accelctl
```

Both compute devices are visible alongside a single control device.

## 5. Clean up

Delete the test Pods and deployment before removing the temporary files.
The deployment includes the entire `device-plugin` namespace.

```bash
kubectl delete -f "$workdir/one.yaml" -f "$workdir/two.yaml" --ignore-not-found
kubectl delete -k "$workdir/base"
rm -r -- "${workdir:?}"
```
