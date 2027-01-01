# LemonPod

A pod that goes wrong on purpose. LemonPod simulates common Kubernetes errors so you can practise troubleshooting and check that your alerts fire.

## Quick start

With no faults set, LemonPod is a healthy web server. Name one or more faults to break it:

```sh
docker build -t lemonpod .
docker run --rm -p 8080:8080 lemonpod                                # healthy
docker run --rm lemonpod crash                                       # exits with code 1
docker run --rm --memory 64m lemonpod oom                            # OOM killed
docker run --rm -p 8080:8080 -e LEMONPOD_FAULTS=readiness,log-spam lemonpod
```

In a cluster:

```sh
kubectl run lemon --image=ghcr.io/kjbflood/lemonpod:latest --env=LEMONPOD_FAULTS=crash --env=LEMONPOD_DELAY=20s
```

Run it in a cluster you can afford to disturb. `cpu`, `oom` and `disk` use real resources, so set resource limits.

To practise, try the [troubleshooting exercises](exercises), which give you a symptom to solve. The [Helm chart](charts/lemonpod) runs LemonPod as a Deployment, DaemonSet or StatefulSet.

## Faults

Set `LEMONPOD_FAULTS` to a comma-separated list, or pass the names as container arguments, which replace the variable.

| Fault | What LemonPod does | What you see in Kubernetes |
| --- | --- | --- |
| `crash` | Exits with `LEMONPOD_EXIT_CODE` | `Error`, then `CrashLoopBackOff` |
| `complete` | Exits with code 0 | `Completed`, then `CrashLoopBackOff` if the pod restarts it |
| `oom` | Uses more and more memory | `OOMKilled`, exit code 137 (needs a memory limit below `LEMONPOD_MEMORY_MAX_MB`) |
| `cpu` | Keeps CPU cores busy | High CPU, and throttling with a CPU limit |
| `disk` | Writes a growing file | Eviction with an `ephemeral-storage` limit, or a full volume |
| `liveness` | Fails `/healthz` | `Unhealthy` events and restarts |
| `readiness` | Fails `/readyz` | Running but `0/1` ready, and no service endpoints |
| `startup` | Fails `/startupz` | Restarts before the pod is ever ready; with a duration, a slow start |
| `hang` | Accepts connections but never answers, metrics included | Probe timeouts and failed scrapes |
| `http-error` | Answers `/` with `LEMONPOD_HTTP_STATUS` | Healthy pod that serves errors |
| `http-latency` | Delays `/` by `LEMONPOD_LATENCY` | Healthy pod that is slow |
| `ignore-sigterm` | Ignores SIGTERM | Stuck in `Terminating` until the grace period ends |
| `log-spam` | Writes many error lines | Noisy logs and log alerts |
| `missing-config` | Exits unless the required variables and files exist | `CrashLoopBackOff` until you supply them |
| `dependency` | Is not ready until it can connect to `LEMONPOD_DEPENDENCY` | DNS, refused or timeout errors in the logs |
| `permission` | Exits unless it can write to `LEMONPOD_WRITE_PATH` | `CrashLoopBackOff` with a permission or read-only error |
| `rbac` | Is not ready until its service account can list pods in its namespace | `403 Forbidden` in the logs |

`missing-config`, `dependency`, `permission` and `rbac` check for a real cause, so fixing the cause fixes the pod.

Errors that happen before a container runs, such as `ImagePullBackOff`, `CreateContainerConfigError`, `FailedMount` or an unschedulable pod, come from the pod spec and not from this image.

## Settings

Durations look like `30s` or `5m`. Invalid settings stop the container with exit code 64 and a message saying what to fix.

| Variable | Default | Meaning |
| --- | --- | --- |
| `LEMONPOD_FAULTS` | none | Faults to simulate |
| `LEMONPOD_DELAY` | `0s` | Healthy time before the faults start |
| `LEMONPOD_DURATION` | `0s` | How long the faults last; `0s` means forever |
| `LEMONPOD_REPEAT` | `false` | Alternate between the delay and the duration, for flapping |
| `LEMONPOD_LISTEN_PORT` | `8080` | HTTP port |
| `LEMONPOD_EXIT_CODE` | `1` | Exit code for `crash`, `missing-config` and `permission` |
| `LEMONPOD_MEMORY_RATE_MB` | `20` | MiB allocated each second |
| `LEMONPOD_MEMORY_MAX_MB` | `1024` | Stop allocating here, to protect nodes when there is no limit; `0` removes the cap |
| `LEMONPOD_CPU_WORKERS` | `1` | Cores to keep busy |
| `LEMONPOD_DISK_PATH` | `/tmp/lemonpod` | Directory to fill |
| `LEMONPOD_DISK_RATE_MB` | `20` | MiB written each second |
| `LEMONPOD_DISK_MAX_MB` | `1024` | Stop writing here; `0` removes the cap |
| `LEMONPOD_HTTP_STATUS` | `500` | Status for `http-error`, from 400 to 599 |
| `LEMONPOD_ERROR_RATE` | `100` | Percentage of requests that fail |
| `LEMONPOD_LATENCY` | `5s` | Delay for `http-latency` |
| `LEMONPOD_LOG_RATE` | `100` | Lines written each second |
| `LEMONPOD_REQUIRED_ENV` | `DATABASE_URL` | Variables `missing-config` needs; the default applies only if no files are listed either |
| `LEMONPOD_REQUIRED_FILES` | none | Files `missing-config` needs |
| `LEMONPOD_DEPENDENCY` | `lemonpod-missing-dependency:5432` | `host:port` to connect to |
| `LEMONPOD_WRITE_PATH` | `/etc/lemonpod.lock` | File `permission` tries to write |

The delay starts again each time the container restarts. Give `crash` or `liveness` a delay to see a pod that works for a while and then fails.

## Endpoints

| Path | Use |
| --- | --- |
| `/` | App traffic, for error-rate and latency alerts |
| `/startupz`, `/healthz`, `/readyz` | Startup, liveness and readiness probes |
| `/metrics` | Prometheus metrics: `lemonpod_fault_active` and `lemonpod_http_requests_total` |

## Security context

The image runs as user and group 65532. It works with a read-only root filesystem and with all capabilities dropped. Only the `disk` fault writes files, so mount a volume at `/tmp` if you use it with a read-only root filesystem.

## Development

`go test ./...` runs the tests. Merging to `main` publishes `latest` and `sha-<commit>` for amd64 and arm64 to `ghcr.io/kjbflood/lemonpod`, and a `v1.2.3` git tag publishes `1.2.3`.
