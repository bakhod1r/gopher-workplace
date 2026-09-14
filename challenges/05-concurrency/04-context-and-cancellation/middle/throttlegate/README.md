# A Cancellable Wait at the Admission Gate

**Level:** middle
**Topic:** 05-concurrency → 04-context-and-cancellation

## Context

The analytics backend can serve four concurrent queries; past that it falls over. A buffered channel of permits is the classic Go semaphore — receive to acquire, send to release. The interesting part is the *wait*. Requests queue at the gate when the backend is busy, and a client that has already hung up must not sit in that queue, must not be admitted, and must certainly not take a permit that another live request could use. So the acquire is a `select` over the semaphore and `ctx.Done()`, with a fast path that refuses an already-finished request before it queues at all.

## Task

Implement the exported function(s) in [throttlegate.go](throttlegate.go) so that:

1. Return `("", ctx.Err())` if the request context is already finished — before touching the semaphore, even when a permit is free.
2. Acquire with `select`: a receive from `slots`, or `<-ctx.Done()` which returns `("", ctx.Err())`.
3. Once a permit is held, release it on every exit path with `defer`.
4. Run `query(ctx)` and return its result and error unchanged.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  RunThrottled(live ctx, semaphore with 2 free permits, query)
Output: "12 rows", nil   (2 permits free again afterwards)
```

**Example 2:**

```
Input:  RunThrottled(cancelled ctx, saturated semaphore, query)
Output: "", context.Canceled   (query never runs)
```

**Example 3:**

```
Input:  RunThrottled(cancelled ctx, semaphore with 2 free permits, query)
Output: "", context.Canceled   (both permits still free — none was taken)
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Channel as a semaphore** | Capacity is the concurrency limit; a receive acquires, a send releases, and `len()` is how many permits are free. |
| 2 | **Cancellable acquire** | Blocking on the semaphore alone makes queue time unbounded and uncancellable; the `Done` arm bounds it by the request. |
| 3 | **Release with `defer`** | The permit must come back after a failed query too, or the pool bleeds capacity one error at a time. |

## Hint

If both a permit and the cancellation are available, `select` would flip a coin — the guard before it settles the question.

## Validate

```bash
make verify
```
