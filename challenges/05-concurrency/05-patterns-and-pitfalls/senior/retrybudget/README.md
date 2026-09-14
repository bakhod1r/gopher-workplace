# Webhook Retry Budget

**Level:** senior
**Topic:** 05-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

Webhook subscribers fail constantly — a deploy, a cold start, a 500 from a framework — so every delivery gets a generous retry budget. The other half of that contract is cancellation: when the caller's request is abandoned, the retries must stop immediately rather than hammering a subscriber on behalf of nobody.

The code in [retrybudget.go](retrybudget.go) compiles and retries correctly, and it keeps retrying long after the caller has gone. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `DeliverWithRetry` so that:

1. Delivery is retried until it succeeds or `attempts` tries are used, and the number of attempts used is returned.
2. Between attempts, a finished context stops the loop and is returned as the error, with the attempts actually used.
3. An already-finished context returns `0, ctx.Err()` without delivering at all.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
DeliverWithRetry(live ctx, "ok-a", 3, deliver) => 1, nil
```

**Example 2:**

```
DeliverWithRetry(live ctx, "dead-a", 3, deliver) => 3, errDeliver
```

**Example 3:**

```
DeliverWithRetry(cancelled ctx, "ok-a", 3, deliver) => 0, context.Canceled
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Cancellation inside a loop** | A context check before the call is what turns a budget into an interruptible budget. |
| 2 | **Checking once is not enough** | The guard at the top of the function only covers cancellation that happened *before* the call. |
| 3 | **Retry amplification** | One abandoned request times `attempts` is how a retry budget turns a blip into an outage. |
| 4 | **Reporting the reason** | Returning `ctx.Err()` rather than the last delivery error tells the caller who stopped the work. |

## Hint

The context is passed into every `deliver` call. Is it ever consulted by the loop itself?

## Validate

```bash
make verify
go test -race ./...
```
