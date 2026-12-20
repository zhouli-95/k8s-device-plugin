# K8S Device Plugin

This Kubernetes device plugin registers resources from a configuration file. You can use simulated devices to learn how Kubernetes assigns devices to Pods without dedicated hardware.

## Quick start

Run these commands from the repository root against a test cluster. Make sure
each node has access to `device-plugin:dev` and `ubuntu:24.04`. Use a cluster
where the `device-plugin` namespace does not already exist. Cleanup deletes
that namespace and everything in it.

1. Deploy Device Plugin

```bash
kubectl apply -k deployments/kustomize/base
```

Check whether the Pod is in Running state.

```bash
kubectl get po -n device-plugin
```

Example Output:

```
NAME                  READY   STATUS    RESTARTS   AGE
device-plugin-82jcs   1/1     Running   0          8s
device-plugin-gscj2   1/1     Running   0          8s
```

2. Check Node resource

```bash
kubectl describe no <node-name>
```

Example Output:

```
Capacity:
  cpu:                12
  ephemeral-storage:  1055762868Ki
  example.com/dev:    8
  hugepages-1Gi:      0
  hugepages-2Mi:      0
  memory:             16286916Ki
  pods:               110
Allocatable:
  cpu:                12
  ephemeral-storage:  1055762868Ki
  example.com/dev:    8
  hugepages-1Gi:      0
  hugepages-2Mi:      0
  memory:             16286916Ki
  pods:               110
...
```

3. Create test pod which requests 1 device.

```bash
kubectl create -f examples/dev-1-example.yaml
```

Check device in pod.

```bash
kubectl exec -it dev-pod-1 -- ls -l /dev/
```

Example Output:

```
crw-rw-rw- 1 root root 1, 3 May  8 14:53 compute-device001
crw-rw-rw- 1 root root 1, 3 May  8 14:53 control-device
```

4. Delete the test Pod and uninstall the plugin.

```bash
kubectl delete -f examples/dev-1-example.yaml
kubectl delete -k deployments/kustomize/base
```

## Advanced usage

### Topology-aware allocation

The quick start uses the base deployment without topology information.
In native mode, follow the [topology-aware allocation guide](docs/guides/topology-aware-allocation.md) to see how occupying one device changes which four devices a Pod receives.
The [allocation specification](docs/specs/topology-aware-allocation-spec.md) explains how the plugin ranks device groups and breaks ties.

## How to develop

Build binary.

```bash
make build
```

Build docker image.

```bash
make docker
```
