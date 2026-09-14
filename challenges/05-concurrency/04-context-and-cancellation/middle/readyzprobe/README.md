# A Readiness Probe That Checks Everything

**Level:** middle
**Topic:** 05-concurrency → 04-context-and-cancellation

## Context

`/readyz` tells the orchestrator whether this pod may receive traffic, and it tells the on-call engineer *why* it may not. That second job is what makes it different from every other fan-out in this topic: it must not stop at the first failure. If Postgres and Redis are both down, an operator who sees only "postgres" restarts the wrong thing. So the checks run concurrently, all of them, each under its own sub-deadline carved from the probe budget — one hanging dependency must not make the kubelet wait on the whole endpoint.

## Task

Implement the exported function(s) in [readyzprobe.go](readyzprobe.go) so that:

1. Return `(nil, false, ctx.Err())` if the scrape context is already finished; an empty check list returns `(nil, true, nil)`.
2. Allocate `results := make([]Result, len(checks))` and run every check in its own goroutine, tracked by a `sync.WaitGroup`.
3. Give each goroutine its own `context.WithTimeout(ctx, perCheck)` with `defer cancel()` inside that goroutine.
4. Write each verdict to `results[i]` — its own index — recording the check's name and the probe's error, whatever it is.
5. After `Wait`, report `ready = true` only when every result has a nil error.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  RunReadinessProbe(live ctx, [postgres, redis, kafka] all healthy, time.Hour)
Output: [{postgres nil} {redis nil} {kafka nil}], true, nil
```

**Example 2:**

```
Input:  RunReadinessProbe(live ctx, [postgres ok, redis down, kafka ok], time.Hour)
Output: [{postgres nil} {redis err} {kafka nil}], false, nil   (all three still ran)
```

**Example 3:**

```
Input:  RunReadinessProbe(live ctx, [postgres ok, redis hanging], 0)
Output: [{postgres nil} {redis DeadlineExceeded}], false, nil
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Collect-all vs fail-fast** | `errgroup` is the wrong tool here: cancelling siblings would hide the diagnosis the probe exists to produce. |
| 2 | **Per-goroutine sub-deadline** | Each check derives its own `WithTimeout` from the probe context, so a slow dependency is contained. |
| 3 | **`defer cancel()` inside the goroutine** | Its scope is the goroutine, so the deferred release runs at the right time — unlike a `defer` in a loop body. |

## Hint

`sync.WaitGroup` plus an indexed results slice: no channel, no mutex, and the report comes out in configuration order.

## Validate

```bash
make verify
```
