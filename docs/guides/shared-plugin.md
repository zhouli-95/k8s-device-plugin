# Share one device across Pods

Use `share` mode to let two Pods access the same compute device. In this
example, a third Pod waits until one of the first two releases its share.

A share lets Kubernetes count concurrent allocations. It does not reserve
device memory or compute time.

## Before you start

- Run the commands from the repository root in one Bash session.
- Point `kubectl` at a disposable cluster with one schedulable node, no
  existing `device-plugin` namespace and no other device plugin advertising
  `example.com/shared-dev`. Cleanup deletes the entire test namespace.
- Make sure the node can run `device-plugin:dev` and `ubuntu:24.04`.

## 1. Configure two shares on one device

The [share overlay](../../deployments/kustomize/overlays/share/kustomization.yaml)
normally advertises 32 shares across eight devices, four per device.
Work on a temporary copy so the repository configuration stays unchanged.

```bash
workdir=$(mktemp -d)
cp -R deployments/kustomize "$workdir/"
overlay="$workdir/kustomize/overlays/share"
```

Keep one compute device and its control device in the ConfigMap.

```bash
cat > "$workdir/kustomize/base/configmap.yaml" <<'YAML'
apiVersion: v1
kind: ConfigMap
metadata:
  name: device-config
data:
  config.json: |
    {
      "domain": "example.com",
      "resource": {
        "name": "dev",
        "controlDevices": [
          {"hostPath": "/dev/null", "containerPath": "/dev/control-device"}
        ],
        "computeDevices": [
          {"id": "device-000", "hostPath": "/dev/null", "containerPath": "/dev/compute-device001"}
        ]
      }
    }
YAML
```

Set `--share-number=2` in the DaemonSet patch and deploy the overlay.
In share mode, the resource name `dev` becomes `shared-dev`.

```bash
cat > "$overlay/share.yaml" <<'YAML'
apiVersion: apps/v1
kind: DaemonSet
metadata:
  name: device-plugin
spec:
  template:
    spec:
      containers:
        - name: device-plugin
          args: ["--plugin-mode=share", "--share-number=2"]
YAML

kubectl apply -k "$overlay"
kubectl -n device-plugin rollout status daemonset/device-plugin --timeout=120s
kubectl wait nodes --all --for='jsonpath={.status.allocatable.example\.com/shared-dev}=2' --timeout=120s
```

## 2. Request one share per Pod

Save three Pod manifests with distinct names. Each Pod requests one unit
of `example.com/shared-dev`. Start only the first two.

```bash
for name in share-a share-b share-c; do
  cat > "$workdir/$name.yaml" <<YAML
apiVersion: v1
kind: Pod
metadata:
  name: $name
  namespace: device-plugin
spec:
  restartPolicy: Never
  terminationGracePeriodSeconds: 0
  containers:
    - name: app
      image: ubuntu:24.04
      command: ["sleep", "3600"]
      resources:
        limits:
          example.com/shared-dev: 1
YAML
done

kubectl create -f "$workdir/share-a.yaml" -f "$workdir/share-b.yaml"
kubectl -n device-plugin wait --for=condition=Ready pod/share-a pod/share-b --timeout=120s
```

## 3. Verify that both Pods see the same device

```bash
for name in share-a share-b; do
  echo "$name"
  kubectl -n device-plugin exec "$name" -- ls -1 /dev/compute-device001 /dev/control-device
done
```

Expected output

```text
share-a
/dev/compute-device001
/dev/control-device
share-b
/dev/compute-device001
/dev/control-device
```

The node has only one configured compute device. Both running Pods can
see it at the same path, and each holds one of its two shares.

## 4. Request a third share and release one

```bash
kubectl create -f "$workdir/share-c.yaml"
kubectl -n device-plugin wait --for=condition=PodScheduled=False pod/share-c --timeout=60s
kubectl -n device-plugin describe pod share-c
```

Look for `Pending` and an event containing `Insufficient example.com/shared-dev`.
The node's allocatable count stays at two even while both shares are in use.

Delete `share-a` to release one share. Leave `share-b` running.

```bash
kubectl delete -f "$workdir/share-a.yaml"
kubectl -n device-plugin wait --for=condition=Ready pod/share-c --timeout=120s
kubectl -n device-plugin exec share-c -- ls -1 /dev/compute-device001
```

The waiting Pod starts without being recreated and lists `/dev/compute-device001`.

## 5. Clean up

Delete the test Pods, the overlay (including the `device-plugin` namespace)
and the temporary files.

```bash
kubectl delete -f "$workdir/share-a.yaml" -f "$workdir/share-b.yaml" -f "$workdir/share-c.yaml" --ignore-not-found
kubectl delete -k "$overlay"
rm -r -- "${workdir:?}"
```
