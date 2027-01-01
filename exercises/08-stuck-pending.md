# 8. Stuck before it gets a node

```sh
exercises/practice.sh start 8
alias k='kubectl -n lemonpod-practice'
```

## Symptom

`KubePodNotReady` fires for `shop-lemonpod`. It was just installed, and its pod has been `Pending` ever since. Other workloads in the cluster are fine, and the nodes are healthy and not busy.

Find out why the pod gets no node, and get it running.

## Hints

Open one at a time.

<details><summary>Hint 1</summary>

`k get pods -o wide` shows no node. Which component chooses the node, and where does it say why it could not?

</details>

<details><summary>Hint 2</summary>

Read the `FailedScheduling` event in `k describe pod`. It counts the nodes and gives a reason for each group.

</details>

<details><summary>Hint 3</summary>

The scheduler looks at requests, not at actual use, so an idle node can still be full.

</details>

<details><summary>Hint 4</summary>

Compare the pod's requests with `Allocatable` in `kubectl describe nodes`. Could any node ever fit this pod?

</details>

## Answer

When you have a cause and a fix, compare them with [the answer](answers/08.md).
