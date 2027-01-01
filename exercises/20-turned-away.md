# 20. Turned away

```sh
exercises/practice.sh start 20
alias k='kubectl -n lemonpod-practice'
```

## Symptom

`shop-lemonpod` was just installed and is not ready. It does not restart, and the app's settings are right. It works in the developers' cluster, where everyone is an administrator.

Find out what is refused, and allow only that.

## Hints

Open one at a time.

<details><summary>Hint 1</summary>

The app is running but says that it is not ready. Ask it why, with `k logs`.

</details>

<details><summary>Hint 2</summary>

The error is an answer from the Kubernetes API. Status 403 means that the API knows who is asking but does not allow it. A 401 would mean that it does not know.

</details>

<details><summary>Hint 3</summary>

The message has all that you need: who asks, which verb, which resource and which namespace.

</details>

<details><summary>Hint 4</summary>

Check it from outside with `k auth can-i list pods --as=system:serviceaccount:lemonpod-practice:shop-lemonpod`. Then create a Role and a RoleBinding for exactly that.

</details>

## Answer

When you have a cause and a fix, compare them with [the answer](answers/20.md).
