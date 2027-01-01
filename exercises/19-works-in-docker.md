# 19. Works in Docker

```sh
exercises/practice.sh start 19
alias k='kubectl -n lemonpod-practice'
```

## Symptom

`shop-lemonpod` was just installed and is in `CrashLoopBackOff`. The developers say: "It starts fine with `docker run` on our laptops, so it must be the cluster."

Find out which difference matters, and get it running without making the container less secure.

## Hints

Open one at a time.

<details><summary>Hint 1</summary>

Start as with any crash: `k logs deployment/shop-lemonpod --previous`.

</details>

<details><summary>Hint 2</summary>

The last line names a path and an error. "Permission denied" and "read-only file system" have different causes. Which one is it?

</details>

<details><summary>Hint 3</summary>

Look at `securityContext` and `volumeMounts` in `k get deployment shop-lemonpod -o yaml`. Which paths can the app write to?

</details>

<details><summary>Hint 4</summary>

You can mount a volume where the app writes, or make the app write where a volume already is. The app reads the path from `LEMONPOD_WRITE_PATH`.

</details>

## Answer

When you have a cause and a fix, compare them with [the answer](answers/19.md).
