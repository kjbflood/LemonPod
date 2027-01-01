# 25. Waiting for storage

```sh
exercises/practice.sh start 25
alias k='kubectl -n lemonpod-practice'
```

## Symptom

`shop-lemonpod` was just installed in this cluster, and its pod is `Pending`. In the cloud cluster that the team came from, the same manifests work.

Find out what is different here, and get it running. The app has not stored any data yet.

## Hints

Open one at a time.

<details><summary>Hint 1</summary>

Read the `FailedScheduling` event in `k describe pod`. Which object does it blame?

</details>

<details><summary>Hint 2</summary>

That object has events of its own: `k describe pvc`.

</details>

<details><summary>Hint 3</summary>

The claim asks for a storage class by name. Which ones does this cluster have? Use `kubectl get storageclass`.

</details>

<details><summary>Hint 4</summary>

You can't change the storage class of an existing claim. What is safe to do with a claim that has never had a volume?

</details>

## Answer

When you have a cause and a fix, compare them with [the answer](answers/25.md).
