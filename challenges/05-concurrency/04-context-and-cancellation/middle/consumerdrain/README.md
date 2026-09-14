# Drain the Queue Without Dropping the Message in Your Hand

**Level:** middle
**Topic:** 05-concurrency → 04-context-and-cancellation

## Context

A queue consumer gets `SIGTERM` during a rolling deploy and the process context is cancelled. Naively threading that context all the way into the handler means the message currently being processed is abandoned mid-transaction: no ack, redelivery in thirty seconds, and — if the handler had already written half its side effects — a duplicate. The correct shutdown has two different meanings for the same signal: *stop taking new work* for the fetch loop, and *you have a grace period to finish* for the message in flight.

## Task

Implement the exported function(s) in [consumerdrain.go](consumerdrain.go) so that:

1. At the top of each iteration, return `(processed, ctx.Err())` if the consumer context is finished.
2. Call `fetch(ctx)`; when it reports `ok == false` the queue is dry — return `(processed, nil)`.
3. Handle the message on `context.WithTimeout(context.WithoutCancel(ctx), grace)` so shutdown cannot interrupt it, and release that timer before the next iteration — not with a `defer` that piles up.
4. Return `(processed, err)` on a handler error, without counting the failed message.
5. Count a message as processed only after its handler returned nil.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  DrainQueue(live ctx, 3 messages, handler that acks, time.Hour)
Output: 3, nil   (4 fetches — the last one finds the queue empty)
```

**Example 2:**

```
Input:  DrainQueue(live ctx, 3 messages, handler that trips shutdown on #2, time.Hour)
Output: 2, context.Canceled   (message 2 still finished; only 2 fetches)
```

**Example 3:**

```
Input:  DrainQueue(cancelled ctx, 3 messages, handler, time.Hour)
Output: 0, context.Canceled   (nothing fetched, nothing handled)
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Two meanings of one cancel** | The loop obeys the shutdown; the in-flight unit of work gets a grace period instead. |
| 2 | **`WithoutCancel` + `WithTimeout`** | Detaching removes the parent deadline as well, so the grace period must be re-imposed explicitly. |
| 3 | **`cancel` in a loop body** | `defer cancel()` inside a loop holds every timer until the function returns; call it as soon as the handler is done. |

## Hint

The guard at the top of the loop is the *only* place the shutdown is honoured. Everything the handler sees is detached.

## Validate

```bash
make verify
```
