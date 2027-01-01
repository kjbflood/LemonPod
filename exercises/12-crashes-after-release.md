# 12. Crashes since the release

```sh
exercises/practice.sh start 12
alias k='kubectl -n lemonpod-practice'
```

## Symptom

`KubePodCrashLooping` fires for `shop-lemonpod`. A new version was released shortly before this began. The rollout finished without errors, and the service works for a short while after each restart.

Restore service first. Then say what you would hand to the developers.

## Hints

Open one at a time.

<details><summary>Hint 1</summary>

How did the last run end, and how long did it last? Use `k describe pod`.

</details>

<details><summary>Hint 2</summary>

Read the log of the run that failed, with `k logs --previous`. Does it name anything that you can fix in the cluster?

</details>

<details><summary>Hint 3</summary>

The log says only that the error was fatal. Nothing is missing that you could supply, so the cause is inside this version.

</details>

<details><summary>Hint 4</summary>

The old version worked. See `k rollout history deployment/shop-lemonpod`, and think about what gets users back soonest.

</details>

## Answer

When you have a cause and a fix, compare them with [the answer](answers/12.md).
