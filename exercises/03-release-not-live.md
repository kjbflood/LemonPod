# 3. The release that isn't live

```sh
exercises/practice.sh start 3
alias k='kubectl -n lemonpod-practice'
```

## Symptom

A developer says: "I released a new version of `shop-lemonpod` a few minutes ago, but I still see the old one." No users complain, and the service answers normally.

Find out where the release is stuck, and leave the service in a good state.

## Hints

Open one at a time.

<details><summary>Hint 1</summary>

Count the pods with `k get pods`. Why are there more than the Deployment asks for?

</details>

<details><summary>Hint 2</summary>

One pod is from the old version and one from the new. Look at the status of the new one.

</details>

<details><summary>Hint 3</summary>

The container has never run, so it has no logs. Use the events at the end of `k describe pod` instead.

</details>

<details><summary>Hint 4</summary>

Read the whole error message. "Not found", "unauthorized" and a timeout have different causes. Compare the image with the old pod's image.

</details>

## Answer

When you have a cause and a fix, compare them with [the answer](answers/03.md).
