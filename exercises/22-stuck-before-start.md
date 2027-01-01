# 22. The release that doesn't get started

```sh
exercises/practice.sh start 22
alias k='kubectl -n lemonpod-practice'
```

## Symptom

A developer released a new version of `shop-lemonpod`. `k rollout status` has been waiting ever since, and the new pod has never been ready. `k logs` on the new pod says that the container is waiting to start. Users still get the old version.

Find out what the new pod is stuck on, and leave the service in a good state.

## Hints

Open one at a time.

<details><summary>Hint 1</summary>

Look at the whole status of the new pod in `k get pods`. What does the part before the colon mean?

</details>

<details><summary>Hint 2</summary>

A pod can have containers that must finish before the main one starts. Find them in `k describe pod`.

</details>

<details><summary>Hint 3</summary>

`k logs` shows the main container unless you name another: `k logs <pod> -c <container>`.

</details>

<details><summary>Hint 4</summary>

The step fails for a reason inside the new version. What state should you leave the Deployment in while the developer looks at it? See `k rollout history deployment/shop-lemonpod`.

</details>

## Answer

When you have a cause and a fix, compare them with [the answer](answers/22.md).
