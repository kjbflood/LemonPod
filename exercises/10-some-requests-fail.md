# 10. Some requests fail

```sh
exercises/practice.sh start 10
alias k='kubectl -n lemonpod-practice'
```

## Symptom

The error-rate alert fires: about half of the requests to `shop-lemonpod` fail. The pod is `Running` and ready with no restarts, and `k get events` shows no warnings. A new version was released shortly before this began.

Confirm the problem yourself, find where the errors come from, and restore service.

## Hints

Open one at a time.

<details><summary>Hint 1</summary>

Kubernetes thinks that all is well, so send some requests yourself. Run `k port-forward service/shop-lemonpod 8080:80`, then use `curl -i localhost:8080/` several times from another terminal.

</details>

<details><summary>Hint 2</summary>

Is the error from the app or from something in front of it? You reached the pod directly, so you have ruled out ingress and load balancers.

</details>

<details><summary>Hint 3</summary>

Check `k logs` for failed requests, and count responses by status code in `localhost:8080/metrics`.

</details>

<details><summary>Hint 4</summary>

The probes use other paths than your users do, so they can't see this. Look at what changed: `k rollout history deployment/shop-lemonpod`.

</details>

## Answer

When you have a cause and a fix, compare them with [the answer](answers/10.md).
