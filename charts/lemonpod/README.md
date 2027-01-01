# LemonPod Helm chart

Runs LemonPod as a Deployment, DaemonSet or StatefulSet, and breaks it in the way you choose.

## Install

From the root of this repository:

```sh
# A healthy Deployment
helm install web charts/lemonpod

# A Deployment that crashes two minutes after each start
helm install crashing charts/lemonpod --set 'faults={crash}' --set timing.delay=2m

# A DaemonSet whose image can't be pulled, in another namespace
helm install agent charts/lemonpod -n practice --create-namespace \
  --set type=DaemonSet --set 'faults={image-pull}'
```

Fix a failure by upgrading without it, for example `helm upgrade crashing charts/lemonpod`.

[examples](examples) has a values file for each workload type. Use one with `-f`.

## Several releases

Install the chart as often as you like, in one namespace or many. Each release gets its own names, labels and service account, and creates nothing outside its namespace. Names start with `<release>-lemonpod`.

## Workload types

Set `type` to `Deployment`, `DaemonSet` or `StatefulSet`. Helm asks the cluster which types it offers, and the install stops with a list of them if yours is missing. `helm template` can't check this, because it doesn't contact a cluster.

A StatefulSet can give each pod its own volume with `statefulSet.persistence.enabled=true`. The `disk` failure then fills that volume. The volumes are deleted with the release unless you set `statefulSet.persistence.retentionPolicy.whenDeleted=Retain`.

## Failures

List one or more in `faults`. Those below come from the pod spec and stop the container from starting. The rest, such as `crash`, `oom` and `readiness`, come from the container and are described in the [main README](../../README.md).

| Failure | What you see |
| --- | --- |
| `image-pull` | `ImagePullBackOff` |
| `config-error` | `CreateContainerConfigError`, for a missing ConfigMap |
| `bad-command` | `StartError`, then `CrashLoopBackOff` |
| `init-crash` | `Init:Error`, then `Init:CrashLoopBackOff` |
| `missing-volume` | Stuck in `ContainerCreating`, with `FailedMount` events |
| `unschedulable` | `Pending`: no node matches the node selector |
| `too-big` | `Pending`: no node has enough CPU |
| `pvc-pending` | `Pending`: the storage class does not exist |

`timing` sets when container failures start, how long they last and whether they repeat. `settings` tunes them. [values.yaml](values.yaml) describes every value.

The default limits keep the failures contained: `oom` is killed at 128 MiB, `cpu` is throttled at 200m, and `disk` is evicted after writing 256 MiB to `/tmp`. An evicted pod shows an `Evicted` event and the status `Completed`, because LemonPod exits cleanly when it is told to stop.

Don't use `helm install --wait` with a failure that keeps the pod from becoming ready, because Helm then waits until it times out.

## Tests

`charts/lemonpod/tests/render.sh` checks the rendered output. It needs Helm, but not a cluster.
