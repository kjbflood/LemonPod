# 24. Pending next to idle nodes

```sh
exercises/practice.sh start 24
alias k='kubectl -n lemonpod-practice'
```

## Symptom

`shop-lemonpod` was just installed, and its pod is `Pending`. The nodes are healthy, and the pod asks for very little CPU and memory.

Find out why no node is good enough, and get it running.

## Hints

Open one at a time.

<details><summary>Hint 1</summary>

Ask the scheduler: read the `FailedScheduling` event in `k describe pod`.

</details>

<details><summary>Hint 2</summary>

The reason is not about CPU or memory. The pod has a rule about which nodes it accepts.

</details>

<details><summary>Hint 3</summary>

Find the rule in `Node-Selectors` in `k describe pod`, and compare it with `kubectl get nodes --show-labels`.

</details>

<details><summary>Hint 4</summary>

Either a node is missing a label, or the rule is wrong. Does any node have a label like it?

</details>

## Answer

When you have a cause and a fix, compare them with [the answer](answers/24.md).
