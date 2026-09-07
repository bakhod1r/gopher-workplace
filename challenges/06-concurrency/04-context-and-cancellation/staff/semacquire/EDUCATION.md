# Semaphore Acquire

## Intuition

`g.slots <- struct{}{}` on a full channel parks the goroutine until a receiver appears. Nothing else can wake it — not a cancel, not a deadline. Consulting `ctx.Err()` on the next line is honest and useless: it reports the truth only once a slot has been granted, which is exactly the outcome the caller no longer wants.

Worse, the buggy version can return an error *while holding a slot*: the send succeeded, then `ctx.Err()` turned out to be non-nil, and the caller — who saw an error — will never call `Release`. Under a burst that is a slow leak of the gate's own capacity.

Cancellation has to be one of the arms of the blocking operation. Then exactly one of the two happens: either the slot is taken and `nil` is returned, or the context wins and nothing is held.

## Approach

1. `select` on the slot send and `ctx.Done()`.
2. Return `nil` from the send arm — the slot is held.
3. Return `ctx.Err()` from the cancellation arm — nothing is held.

## Solution

```go
select {
case g.slots <- struct{}{}:
	return nil
case <-ctx.Done():
	return ctx.Err()
}
```

## Walkthrough

- `TestAcquireAndRelease` passes with the bug: with a free slot the send never blocks.
- `TestQueuedRequestGivesUp` is the discriminator, and it asserts both halves — the error identity *and* `Held()`, which catches the "returned an error while holding a slot" variant.
- `TestDeadlineWhileQueued` covers deadlines, so a fix that only handles explicit cancels fails.
- `TestBurstOfAbandonedRequestsDrains` is the pressure test: 500 queued requests abandoned at once, all of which must return, with the gate still holding exactly the one legitimate slot.
- Every wait is bounded, because the bug's symptom is an indefinite park.

## Pitfalls

- Blocking on a semaphore without a cancellation arm — the defect here.
- Checking `ctx.Err()` before the send instead of after: still uncancellable once parked.
- A non-blocking `select … default` acquire: never queues at all, so a busy gate rejects everyone instantly.
- Returning an error after a successful acquire without releasing: the caller sees a failure and the slot is gone for good.
