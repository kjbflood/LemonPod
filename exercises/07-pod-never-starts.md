# 7. The pod that never starts

```sh
exercises/practice.sh start 7
alias k='kubectl -n lemonpod-practice'
```

## Symptom

`KubeContainerWaiting` fires for `shop-lemonpod`. It was just installed in this namespace. The same chart works in another namespace. The pod exists and is assigned to a node, but `k logs` returns an error instead of logs.

Find out what the container is waiting for, and get it running.

## Hints

Open one at a time.

<details><summary>Hint 1</summary>

There are no logs because the container was never created. The pod's status and events are all you have.

</details>

<details><summary>Hint 2</summary>

The status in `k get pods` says which stage fails. The image was pulled, so that is not it.

</details>

<details><summary>Hint 3</summary>

The event with the reason `Failed` names an object. Does it exist? Use `k get configmaps`.

</details>

<details><summary>Hint 4</summary>

Ask the pod spec which key it needs: `k get deployment shop-lemonpod -o yaml`, and look for `valueFrom`.

</details>

## Answer

When you have a cause and a fix, compare them with [the answer](answers/07.md).
