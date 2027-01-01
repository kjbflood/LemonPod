# 17. The log bill

```sh
exercises/practice.sh start 17
alias k='kubectl -n lemonpod-practice'
```

## Symptom

The logging team writes: "`shop-lemonpod` sends more logs than the rest of the cluster together, and we are about to drop its logs." The service itself works. A new version was released shortly before this began.

Measure how much it logs, find out what it logs, and stop it.

## Hints

Open one at a time.

<details><summary>Hint 1</summary>

Measure first: `k logs deployment/shop-lemonpod --since=10s | wc -l`.

</details>

<details><summary>Hint 2</summary>

Don't read it line by line. Look at a few lines with `--tail=5`, then count the distinct messages with `sort` and `uniq -c`. Remove the parts that change, such as the time.

</details>

<details><summary>Hint 3</summary>

One message makes up nearly everything. Is it tied to requests, or does it continue when nobody uses the service?

</details>

<details><summary>Hint 4</summary>

When did it start? See `k rollout history deployment/shop-lemonpod`.

</details>

## Answer

When you have a cause and a fix, compare them with [the answer](answers/17.md).
