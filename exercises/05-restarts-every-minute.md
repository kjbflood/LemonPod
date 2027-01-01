# 5. Restarts about once a minute

```sh
exercises/practice.sh start 5
alias k='kubectl -n lemonpod-practice'
```

## Symptom

The restart count of `shop-lemonpod` climbs by one about every minute. Between restarts it works. Somebody has already looked at it and says: "The exit code is 0, so it isn't crashing." A new version was released shortly before this began.

Find out who or what stops the container, and restore service.

## Hints

Open one at a time.

<details><summary>Hint 1</summary>

An exit code of 0 means that the process ended cleanly. A server has no reason to end by itself, so something may have asked it to.

</details>

<details><summary>Hint 2</summary>

The last line of `k logs --previous` says why the app shut down.

</details>

<details><summary>Hint 3</summary>

SIGTERM came from the kubelet. Its reason is in the events: look for `Killing` and `Unhealthy`.

</details>

<details><summary>Hint 4</summary>

Work out the timing from the probe settings in `k describe pod`: how long after the first failed check is the container restarted? Then ask what changed recently.

</details>

## Answer

When you have a cause and a fix, compare them with [the answer](answers/05.md).
