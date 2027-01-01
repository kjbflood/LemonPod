# 15. Requests that never finish

```sh
exercises/practice.sh start 15
alias k='kubectl -n lemonpod-practice'
```

## Symptom

Requests to `shop-lemonpod` time out. They are not refused, and no error comes back. It recovers by itself for a short while, then does it again. The logs show nothing unusual, and Prometheus can't scrape the pod while it happens. A new version was released shortly before this began.

Find out what state the app is in when it happens, and restore service.

## Hints

Open one at a time.

<details><summary>Hint 1</summary>

Look at the restart count and the events in `k describe pod`. Who restarts the container?

</details>

<details><summary>Hint 2</summary>

Read the message of the failed probes. How does it differ from a probe that gets a 503?

</details>

<details><summary>Hint 3</summary>

The app accepts the connection but never answers, on every path. The logs stay silent because no request is ever finished.

</details>

<details><summary>Hint 4</summary>

The restart clears it for a while, so the liveness probe does its job here. What changed recently? See `k rollout history deployment/shop-lemonpod`.

</details>

## Answer

When you have a cause and a fix, compare them with [the answer](answers/15.md).
