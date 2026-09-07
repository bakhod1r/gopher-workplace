# Webhook Fan-Out With Retries

**Level:** middle
**Topic:** 06-concurrency → 05-patterns-and-pitfalls

## Context

When an event fires, the platform must POST it to every subscriber endpoint. Subscribers are flaky, so each delivery gets a small retry budget; subscribers are also numerous, so deliveries run under a concurrency cap that protects the outbound connection pool. A subscriber that burns its whole budget fails the event, and the rest of the fan-out is cancelled.

## Task

Implement the stubbed function in [webhookretry.go](webhookretry.go) so that:

1. Deliver to every endpoint concurrently with at most `limit` in flight, using a buffered channel as a counting semaphore.
2. Retry a failing endpoint until it succeeds or `attempts` tries are used; record the attempt count used.
3. Stop retrying between attempts when the shared context is finished.
4. On the first exhausted endpoint, cancel the rest and return that delivery error with a nil slice.
5. Return `ctx.Err()` with a nil slice for an already-finished context, `nil, nil` for no subscribers, and results in endpoint order otherwise. A `limit` or `attempts` below 1 counts as 1.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  DeliverAll(live ctx, ["ok-a" "flaky-2"], 2, 3, deliver)
Output: [{ok-a 1} {flaky-2 2}], nil
```

**Example 2:**

```
Input:  DeliverAll(live ctx, ["ok-a" "dead-b"], 2, 3, deliver)
Output: nil, errDeliver
```

**Example 3:**

```
Input:  DeliverAll(cancelled ctx, ["ok-a"], 2, 3, deliver)
Output: nil, context.Canceled
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Semaphore + retry | The slot is held for the whole retry loop, so the cap counts endpoints in flight, not attempts. |
| 2 | Cancellation inside a loop | Checking `runCtx.Err()` before each attempt turns a doomed retry budget into an immediate exit. |
| 3 | Acquire before `go` | Taking the slot in the loop body bounds live goroutines as well as live deliveries. |
| 4 | Per-index result slots | `out[i]` is written by exactly one goroutine, so the ordered report needs no lock. |

## Hint

`sem := make(chan struct{}, limit)`; send before `go`, `defer func() { <-sem }()` inside. The retry loop is `for attempt := 1; attempt <= attempts; attempt++` with a `runCtx.Err()` check at the top.

## Validate

```bash
make verify
```
