# Troubleshooting exercises

Each exercise breaks LemonPod in a test cluster and gives you the symptom as an on-call person would get it. Find the cause, fix it, and show that it is fixed. The hints go from a small push to nearly the answer, and the answers are in separate files.

The exercises assume that you know `kubectl get`, `describe` and `logs`, but have not fixed many real incidents.

## Before you start

You need `kubectl`, Helm and a cluster you can afford to disturb, such as [kind](https://kind.sigs.k8s.io). Check that `kubectl config current-context` names that cluster.

From the root of this repository:

```sh
exercises/practice.sh start 1                   # breaks something; wait two minutes
alias k='kubectl -n lemonpod-practice'          # used in all exercises
exercises/practice.sh stop                      # cleans up
```

Everything runs in the namespace `lemonpod-practice`. Both `start` and `stop` delete that namespace with everything in it, so don't keep anything else there.

## Play fair

LemonPod does not hide what it simulates. These would tell you the answer, so skip them:

- `LEMONPOD_FAULTS` in `k describe pod` or the Deployment. Some hints point to other `LEMONPOD_` variables, which are the app's settings.
- `faults=[...]` in the first log lines, and `lemonpod_fault_active` in the metrics
- `helm get values` and `helm status`
- The contents of `practice.sh`

Fix the problem with `kubectl`, as the exercise asks, and not by turning off the fault.

## Exercises

| | Symptom |
| --- | --- |
| 01 | [Restarting since it was installed](01-restarting-since-install.md) |
| 02 | [Works, then restarts](02-works-then-restarts.md) |
| 03 | [The release that isn't live](03-release-not-live.md) |
| 04 | [Running, but no traffic](04-no-traffic.md) |
| 05 | [Restarts about once a minute](05-restarts-every-minute.md) |
| 06 | [Never becomes ready](06-never-becomes-ready.md) |
| 07 | [The pod that never starts](07-pod-never-starts.md) |
| 08 | [Stuck before it gets a node](08-stuck-pending.md) |
| 09 | [Slow work on an idle node](09-cpu-alert.md) |
| 10 | [Some requests fail](10-some-requests-fail.md) |
| 11 | [Every page is slow](11-slow-pages.md) |
| 12 | [Crashes since the release](12-crashes-after-release.md) |
| 13 | [It finishes, then it restarts](13-finishes-and-restarts.md) |
| 14 | [Pods keep being replaced](14-pods-keep-being-replaced.md) |
| 15 | [Requests that never finish](15-requests-never-finish.md) |
| 16 | [Slow to stop](16-slow-to-stop.md) |
| 17 | [The log bill](17-log-bill.md) |
| 18 | [Waiting for something](18-waiting-for-something.md) |
| 19 | [Works in Docker](19-works-in-docker.md) |
| 20 | [Turned away](20-turned-away.md) |
| 21 | [Crashes without a word](21-no-logs-at-all.md) |
| 22 | [The release that doesn't get started](22-stuck-before-start.md) |
| 23 | [Creating forever](23-creating-forever.md) |
| 24 | [Pending next to idle nodes](24-idle-nodes.md) |
| 25 | [Waiting for storage](25-waiting-for-storage.md) |

The alert names come from the [kubernetes-mixin](https://github.com/kubernetes-monitoring/kubernetes-mixin) rules, which many Prometheus setups use. You don't need Prometheus for any exercise. Some alerts need 15 minutes or more to fire, so don't wait for them.
