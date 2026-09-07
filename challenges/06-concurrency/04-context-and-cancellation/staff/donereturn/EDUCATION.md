# Done Return

## Intuition

`ctx.Done()` is a channel that is *closed* on cancellation, and a closed channel is permanently ready to receive. The `select` therefore picks that arm every time from then on — and the arm does nothing but fall through to the bottom of the loop. The worker spins at full speed, forever, having correctly noticed the cancellation it never acts on.

The symptom is not a wrong answer; it is a worker that never returns. The pool's shutdown blocks waiting for it, and in a long-running process the same shape (a cancelled worker that keeps looping) burns a core while holding a slot nobody else can use.

Noticing cancellation and stopping are two different things, and only the second one is what the caller is waiting for.

## Approach

1. Return from the cancellation arm.
2. Return the count processed so far, so the caller can account for the work.
3. Leave the stream-closed arm as it is — it is already a correct exit.

## Solution

```go
select {
case <-ctx.Done():
	// The worker is cancelled: stop taking new work and hand the slot back.
	return processed

case job, ok := <-jobs:
	if !ok {
		return processed
	}
	do(job)
	processed++
}
```

## Walkthrough

- `TestWorkerDrainsTheStream` passes with the bug: nothing is ever cancelled, so the broken arm is never selected.
- `runWorker` bounds every call, because the failure mode is a worker that never comes back — the suite must report that, not reproduce it.
- `TestCancelledWorkerReturns` uses an already-cancelled context with queued work, which is the smallest possible reproduction.
- `TestCancelDuringWorkStopsThePool` is the scale form: 200 workers on an endless stream, all of which must return, followed by a goroutine settle to prove they really exited.
- Returning `processed` rather than 0 keeps the accounting honest — the pool can report how much work was done before the shutdown.

## Pitfalls

- A `case <-ctx.Done():` arm with no `return`, `break` out of the loop, or state change — the defect here.
- `break` inside a `select`: it breaks the *select*, not the enclosing `for`; a labelled break or a `return` is required.
- Draining remaining jobs "to be tidy" after cancellation: that is the opposite of what a shutdown asked for.
- Returning 0 on cancellation: the work was done, and the caller can no longer tell how far it got.
