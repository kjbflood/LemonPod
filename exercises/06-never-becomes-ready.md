# 6. Never becomes ready

```sh
exercises/practice.sh start 6
alias k='kubectl -n lemonpod-practice'
```

## Symptom

`shop-lemonpod` was just installed and has never been ready. It restarts about every 30 seconds. The developers say: "It works on our machines. It only needs about a minute to load its data when it starts."

Find out why it never finishes starting, and fix it without changing the app.

## Hints

Open one at a time.

<details><summary>Hint 1</summary>

Compare how long each run lasts with how long the developers say that the app needs.

</details>

<details><summary>Hint 2</summary>

The events in `k describe pod` say who ends each run, and which probe is behind it.

</details>

<details><summary>Hint 3</summary>

Find the `Startup` line in `k describe pod`. Multiply `period` by `#failure` to get the time the app has to start.

</details>

<details><summary>Hint 4</summary>

The app needs more time than the probe allows. Which of the two can you change?

</details>

## Answer

When you have a cause and a fix, compare them with [the answer](answers/06.md).
