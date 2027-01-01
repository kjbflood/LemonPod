# 1. Restarting since it was installed

```sh
exercises/practice.sh start 1
alias k='kubectl -n lemonpod-practice'
```

## Symptom

`KubePodCrashLooping` fires for `shop-lemonpod`. The service was installed for the first time a few minutes ago and has never worked. Its pod keeps restarting, and the gap between restarts is growing.

Find out why it restarts, and get it running.

## Hints

Open one at a time.

<details><summary>Hint 1</summary>

The pod status tells you that the container keeps exiting, not why. How did the last run end?

</details>

<details><summary>Hint 2</summary>

`k describe pod` shows the last state and exit code. An exit code of 1 means that the app chose to stop, so the app is the one to ask.

</details>

<details><summary>Hint 3</summary>

The container may be between runs, so read the logs of the run that failed: add `--previous` to `k logs`.

</details>

<details><summary>Hint 4</summary>

The last log line names something the app needs and does not have. Compare it with the environment in `k describe pod`.

</details>

## Answer

When you have a cause and a fix, compare them with [the answer](answers/01.md).
