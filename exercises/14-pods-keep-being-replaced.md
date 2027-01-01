# 14. Pods keep being replaced

```sh
exercises/practice.sh start 14
alias k='kubectl -n lemonpod-practice'
```

## Symptom

The pod of `shop-lemonpod` disappears every few minutes, and a new one with another name takes its place. Old pods stay in the list. No container has restarted, and nobody has released or deleted anything.

Find out what removes the pods, and stop it. This one is slow: wait five minutes after you start it.

## Hints

Open one at a time.

<details><summary>Hint 1</summary>

A crash restarts the container in the same pod. Here the whole pod is replaced, so something outside the container ended it.

</details>

<details><summary>Hint 2</summary>

The events outlive the pod for a while: `k get events --sort-by=.lastTimestamp`. Look for warnings.

</details>

<details><summary>Hint 3</summary>

The event names a volume and a limit. Find that volume in `k describe pod`.

</details>

<details><summary>Hint 4</summary>

The logs say how much the app writes, and where. Does it keep growing, or does it stop at a size you can allow?

</details>

## Answer

When you have a cause and a fix, compare them with [the answer](answers/14.md).
