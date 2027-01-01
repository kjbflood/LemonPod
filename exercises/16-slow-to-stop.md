# 16. Slow to stop

```sh
exercises/practice.sh start 16
alias k='kubectl -n lemonpod-practice'
```

## Symptom

Since the last release, every deployment and node drain that involves `shop-lemonpod` takes half a minute longer. The old pod stays in `Terminating`. Users notice nothing while the pod runs.

Delete the pod to see it happen. Find out why it takes so long, and fix it.

## Hints

Open one at a time.

<details><summary>Hint 1</summary>

Time it: `time k delete pod -l app.kubernetes.io/instance=shop`. Is the time about the same on each try?

</details>

<details><summary>Hint 2</summary>

Compare that time with `terminationGracePeriodSeconds` in `k get deployment shop-lemonpod -o yaml`.

</details>

<details><summary>Hint 3</summary>

Kubernetes sends SIGTERM, waits for the grace period, then sends SIGKILL. Follow the log with `k logs -f deployment/shop-lemonpod` while you delete the pod from another terminal.

</details>

<details><summary>Hint 4</summary>

The app is told to stop and does not. A shorter grace period would hide that. See `k rollout history deployment/shop-lemonpod`.

</details>

## Answer

When you have a cause and a fix, compare them with [the answer](answers/16.md).
