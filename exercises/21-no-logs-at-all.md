# 21. Crashes without a word

```sh
exercises/practice.sh start 21
alias k='kubectl -n lemonpod-practice'
```

## Symptom

`shop-lemonpod` was just installed. Its status changes between `RunContainerError` and `CrashLoopBackOff`, and its log is empty. The image was pulled without problems.

Find out why it fails before it can log anything, and get it running.

## Hints

Open one at a time.

<details><summary>Hint 1</summary>

An empty log means that the app never ran. So look at what Kubernetes says about the container, not at what the app says.

</details>

<details><summary>Hint 2</summary>

Look at `Last State` in `k describe pod`. It has a reason, an exit code and a message.

</details>

<details><summary>Hint 3</summary>

The message is long. The end says which file could not be found.

</details>

<details><summary>Hint 4</summary>

Compare `command` in `k get deployment shop-lemonpod -o yaml` with what the image runs by default. `command` replaces the image's entrypoint.

</details>

## Answer

When you have a cause and a fix, compare them with [the answer](answers/21.md).
