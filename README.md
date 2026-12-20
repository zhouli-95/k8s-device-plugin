# K8S Device Plugin

This Kubernetes device plugin registers resources from a configuration file. You can use simulated devices to learn how Kubernetes assigns devices to Pods without dedicated hardware.

## Quick start

Run these commands from the repository root against a test cluster. Make sure
each node has access to `device-plugin:dev` and `ubuntu:24.04`. Use a cluster
where the `device-plugin` namespace does not already exist. Cleanup deletes
that namespace and everything in it.

### 1. Deploy the plugin

```bash
kubectl apply -k deployments/kustomize/base
kubectl -n device-plugin rollout status daemonset/device-plugin --timeout=120s
```

### 2. Check node capacity

The base deployment advertises eight simulated compute devices on each
node running the plugin. Registration can take a few seconds.

```bash
kubectl get nodes -o 'custom-columns=NODE:.metadata.name,DEVICES:.status.allocatable.example\.com/dev'
```

Wait until at least one schedulable node shows `8` in the `DEVICES` column.

### 3. Request one device

```bash
kubectl create -f examples/dev-1-example.yaml
kubectl wait --for=condition=Ready pod/dev-pod-1 --timeout=120s
kubectl exec dev-pod-1 -- sh -c 'ls -1 /dev/compute-device* /dev/control-device'
```

The Pod receives one compute device and a common control device. The
compute device number may vary.

```text
/dev/compute-device001
/dev/control-device
```

### 4. Clean up

```bash
kubectl delete -f examples/dev-1-example.yaml
kubectl delete -k deployments/kustomize/base
```

## Advanced usage

Run each guide separately after cleaning up the previous deployment.

| Topic | What you can try | Documentation |
| --- | --- | --- |
| Native allocation | Customize the resource name, device count and paths inside the container. | [Guide](docs/guides/native-plugin.md) · [Spec](docs/specs/native-plugin-spec.md) |
| Device sharing | Let two Pods use one device and see when a third Pod can start. | [Guide](docs/guides/shared-plugin.md) · [Spec](docs/specs/shared-plugin-spec.md) |
| Device injection | Compare `native`, `cdi-annotation` and `cdi-cri` with `crictl inspect`. | [Guide](docs/guides/device-strategy.md) · [Spec](docs/specs/device-strategy-spec.md) |
| Topology-aware allocation | See how occupying one device changes which group of four a Pod receives in native mode. | [Guide](docs/guides/topology-aware-allocation.md) · [Spec](docs/specs/topology-aware-allocation-spec.md) |

## How to develop

Build binary.

```bash
make build
```

Build docker image.

```bash
make docker
```
