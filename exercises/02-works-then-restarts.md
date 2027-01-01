# 2. Works, then restarts

```sh
exercises/practice.sh start 2
alias k='kubectl -n lemonpod-practice'
```

## Symptom

`KubePodCrashLooping` fires for `shop-lemonpod`. Users say that the service works for a short while, drops out, and comes back. The application logs contain no errors.

Find out what ends the container, and stop it from happening.

## Hints

Open one at a time.

<details><summary>Hint 1</summary>

The app runs normally and then stops without logging an error. Think about what can end a process without giving it the chance to log.

</details>

<details><summary>Hint 2</summary>

Look at `Last State` in `k describe pod`, both the reason and the exit code.

</details>

<details><summary>Hint 3</summary>

Exit codes above 128 mean that a signal ended the process: subtract 128 to get the signal. Signal 9 can't be caught.

</details>

<details><summary>Hint 4</summary>

Compare the last memory figure in `k logs --previous` with the container's memory limit. Then work out how much the app needs when nothing stops it.

</details>

## Answer

When you have a cause and a fix, compare them with [the answer](answers/02.md).
