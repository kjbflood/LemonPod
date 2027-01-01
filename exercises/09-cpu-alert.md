# 9. Slow work on an idle node

```sh
exercises/practice.sh start 9
alias k='kubectl -n lemonpod-practice'
```

## Symptom

`CPUThrottlingHigh` fires for `shop-lemonpod`. Its work takes several times longer than it did in testing. The pod is ready, has not restarted and logs no errors. The node has plenty of free CPU.

Show that CPU is what holds it back, and fix it.

## Hints

Open one at a time.

<details><summary>Hint 1</summary>

The node has free CPU, but the container can't use it. What could stop it?

</details>

<details><summary>Hint 2</summary>

Find the CPU limit in `k describe pod`. How does the container's use compare? `k top pod` shows it if the cluster has metrics-server, but use alone does not prove that there is a problem.

</details>

<details><summary>Hint 3</summary>

The kernel counts throttling. Read `cpu.stat` inside the container with `k exec`. It is in `/sys/fs/cgroup` with cgroup v2, and in `/sys/fs/cgroup/cpu` with v1.

</details>

<details><summary>Hint 4</summary>

Compare `nr_throttled` with `nr_periods`. Then work out how much CPU the app needs: the logs say how many workers it runs, and each can fill one core.

</details>

## Answer

When you have a cause and a fix, compare them with [the answer](answers/09.md).
