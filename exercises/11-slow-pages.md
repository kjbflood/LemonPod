# 11. Every page is slow

```sh
exercises/practice.sh start 11
alias k='kubectl -n lemonpod-practice'
```

## Symptom

Users say that every page of `shop-lemonpod` takes seconds to load. Nothing fails. The pod is `Running` and ready with no restarts, and its logs contain no errors. A new version was released shortly before this began.

Measure the delay, find where it comes from, and restore service.

## Hints

Open one at a time.

<details><summary>Hint 1</summary>

Measure before you guess. Run `k port-forward service/shop-lemonpod 8080:80`, then `curl -s -o /dev/null -w '%{http_code} %{time_total}s\n' localhost:8080/` from another terminal.

</details>

<details><summary>Hint 2</summary>

Is the delay random or nearly the same each time? A constant delay looks like a wait, such as a timeout or a sleep, more than a shortage of resources.

</details>

<details><summary>Hint 3</summary>

Time a path that does less, such as `localhost:8080/healthz`. If it is fast, the network and the process are fine, and the delay is in how the app handles `/`.

</details>

<details><summary>Hint 4</summary>

Rule out CPU throttling as in exercise 9. Then look at what changed: `k rollout history deployment/shop-lemonpod`.

</details>

## Answer

When you have a cause and a fix, compare them with [the answer](answers/11.md).
