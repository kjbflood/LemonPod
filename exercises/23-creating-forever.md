# 23. Creating forever

```sh
exercises/practice.sh start 23
alias k='kubectl -n lemonpod-practice'
```

## Symptom

`shop-lemonpod` was just installed. Its pod has a node, but has been in `ContainerCreating` for minutes. `k logs` says that the container is waiting to start.

Find out what the node is waiting for, and get it running.

## Hints

Open one at a time.

<details><summary>Hint 1</summary>

`ContainerCreating` covers all that the node does before the start: network, volumes and images. The events say which one is stuck.

</details>

<details><summary>Hint 2</summary>

Look at the end of `k describe pod` for `FailedMount`.

</details>

<details><summary>Hint 3</summary>

The event names a volume and the object behind it. Does that object exist in this namespace?

</details>

<details><summary>Hint 4</summary>

Create it, and then be patient. The node tries again with growing pauses.

</details>

## Answer

When you have a cause and a fix, compare them with [the answer](answers/23.md).
