# 4. Running, but no traffic

```sh
exercises/practice.sh start 4
alias k='kubectl -n lemonpod-practice'
```

## Symptom

`KubeDeploymentReplicasMismatch` fires for `shop-lemonpod`. Callers inside the cluster get "connection refused" from the service. The pod is `Running` and has not restarted. A new version was released shortly before this began.

Find out why no requests arrive, and restore service.

## Hints

Open one at a time.

<details><summary>Hint 1</summary>

`Running` only means that the process is alive. Look at the `READY` column.

</details>

<details><summary>Hint 2</summary>

A Service sends traffic only to ready pods. Check what it has with `k describe endpointslices`. Don't rely on the `ENDPOINTS` column of `k get`, which also lists addresses that are not ready.

</details>

<details><summary>Hint 3</summary>

The events in `k describe pod` say which of the three probes fails, and how the app answers it.

</details>

<details><summary>Hint 4</summary>

The pod was ready at first, so the probe itself can work. What changed recently? See `k rollout history deployment/shop-lemonpod`.

</details>

## Answer

When you have a cause and a fix, compare them with [the answer](answers/04.md).
