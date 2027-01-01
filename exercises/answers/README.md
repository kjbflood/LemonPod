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

Exercise 1 uses `missing-config` and not `crash`, because `crash` leaves no cause to find.
