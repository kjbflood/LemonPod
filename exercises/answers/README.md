# Answers

This list spoils the exercises. Use it to pick one for a given error, for example when you prepare a session for others.

| Error | Exercise | Fault |
| --- | --- | --- |
| CrashLoopBackOff | [1](01.md) | `missing-config` |
| OOMKilled | [2](02.md) | `oom` |
| ImagePullBackOff | [3](03.md) | `image-pull` |
| Failing readiness probe | [4](04.md) | `readiness` |
| Failing liveness probe | [5](05.md) | `liveness` |
| Failing startup probe | [6](06.md) | `startup` |
| CreateContainerConfigError | [7](07.md) | `config-error` |
| Pending, requests too big | [8](08.md) | `too-big` |
| CPU throttling | [9](09.md) | `cpu` |
| HTTP 5xx | [10](10.md) | `http-error` |
| Slow responses | [11](11.md) | `http-latency` |
| Crash after a bad release | [12](12.md) | `crash` |
| One-time task in a Deployment | [13](13.md) | `complete` |
| Evicted for disk use | [14](14.md) | `disk` |
| App hangs, probe timeouts | [15](15.md) | `hang` |
| Stuck in Terminating | [16](16.md) | `ignore-sigterm` |
| Log flood | [17](17.md) | `log-spam` |
| Dependency not found in DNS | [18](18.md) | `dependency` |
| Read-only filesystem | [19](19.md) | `permission` |
| RBAC, 403 Forbidden | [20](20.md) | `rbac` |
| StartError, bad command | [21](21.md) | `bad-command` |
| Init:CrashLoopBackOff | [22](22.md) | `init-crash` |
| ContainerCreating, FailedMount | [23](23.md) | `missing-volume` |
| Pending, node selector | [24](24.md) | `unschedulable` |
| Pending, unbound volume claim | [25](25.md) | `pvc-pending` |
