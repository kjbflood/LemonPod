# 18. Waiting for something

```sh
exercises/practice.sh start 18
alias k='kubectl -n lemonpod-practice'
```

## Symptom

`shop-lemonpod` was just installed and is not ready. It does not restart. Its database, which runs in the same namespace, is healthy.

Find out what it is waiting for, and get it ready without changing the database.

## Hints

Open one at a time.

<details><summary>Hint 1</summary>

`0/1 Running` with no restarts means that the readiness probe fails. The probe only says that the app is not ready, so ask the app why, with `k logs`.

</details>

<details><summary>Hint 2</summary>

Read the whole error, up to the end. Did the lookup of the name fail, did the other side refuse, or did nothing answer?

</details>

<details><summary>Hint 3</summary>

The name does not exist. Which Services are there? Use `k get services`.

</details>

<details><summary>Hint 4</summary>

Compare the name that the app uses with the name of the database's Service. The app reads the address from its environment: see `LEMONPOD_DEPENDENCY` in `k describe pod`.

</details>

## Answer

When you have a cause and a fix, compare them with [the answer](answers/18.md).
