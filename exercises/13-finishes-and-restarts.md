# 13. It finishes, then it restarts

```sh
exercises/practice.sh start 13
alias k='kubectl -n lemonpod-practice'
```

## Symptom

`KubePodCrashLooping` fires for `shop-lemonpod`, a new data import that a colleague installed today. They say: "The logs say that the import worked. Why does Kubernetes think that it crashes?"

Explain what happens, and make the import run once.

## Hints

Open one at a time.

<details><summary>Hint 1</summary>

Look at the reason and the exit code under `Last State` in `k describe pod`.

</details>

<details><summary>Hint 2</summary>

Exit code 0 means success, and no probe failed. So nothing went wrong in the container. Read its last log line with `k logs --previous`.

</details>

<details><summary>Hint 3</summary>

Kubernetes restarts the container even after a success. Which kind of workload is this, and what does that kind promise?

</details>

<details><summary>Hint 4</summary>

A Deployment keeps its pods running forever. Which kind of workload runs something until it finishes?

</details>

## Answer

When you have a cause and a fix, compare them with [the answer](answers/13.md).
