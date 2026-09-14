# Shutdown Wait

## Intuition

Shutdown is two steps, and the planted code performs only the first. `w.cancel()` announces that the process is going away; it does not wait for anybody to hear it. `Stop` returns immediately, the caller exits the process, and every flush still in flight dies mid-write — records that were already acknowledged to the client.

`w.wg.Wait()` is the second step. The `WaitGroup` is already maintained correctly (`Add` before the goroutine, `Done` deferred inside it), so the drain is one line — which is what makes the omission easy to miss in review: everything *looks* like a shutdown.

Order matters in both directions. Cancelling without waiting loses work; waiting without cancelling hangs, because flushes that watch the context would never be told to finish.

## Approach

1. Cancel first, so in-flight flushes learn the shutdown has begun.
2. Then `Wait`, so `Stop` returns only once they are done.

## Solution

```go
w.cancel()
w.wg.Wait()
```

## Walkthrough

- `TestStopOnAnIdleWriter` passes with the bug and guards the fix against blocking when there is nothing to drain.
- `TestStopWaitsForInFlightFlushes` is the smallest discriminator: one record, one 50ms flush, and the buggy `Stop` returns having flushed nothing.
- `TestStopWaitsForEveryAcceptedRecord` states the loss in the operator's terms — "N acknowledged records were lost on shutdown" — and settles the goroutine count afterwards.
- `TestStopCancelsTheFlushContext` keeps the cancel honest: a fix that only waits would hang on a flush that is waiting for `ctx.Done()`, and the bounded `stopWithin` reports it.
- Every call to `Stop` in the tests is bounded, because both failure modes — returning too early and never returning — must be reported rather than reproduced.

## Pitfalls

- Cancelling without draining — the defect here.
- `Wait` before `Cancel`: flushes that wait for the shutdown signal never get it, and `Stop` blocks forever.
- Calling `Stop` twice: `cancel` is idempotent and `Wait` is safe once the counter is zero, but a `Stop` that also closed a channel would need `sync.Once`.
- Accepting new records after `Stop` has started waiting: `Add` after `Wait` has begun is a race, and the standard library documents it as such.
