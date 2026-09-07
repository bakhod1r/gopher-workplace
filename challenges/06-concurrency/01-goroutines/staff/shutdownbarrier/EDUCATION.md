# Shutdown Barrier

## Intuition

A channel send is a hand-off to *one* receiver. With a thousand workers blocked on `<-b.gate`, `b.gate <- struct{}{}` satisfies exactly one of them; the other 999 stay parked forever, and `Release` itself would block if nobody were waiting at all.

Closing the channel is the broadcast primitive. A closed channel is permanently ready to receive, so every waiter is woken, and every worker that arrives *later* also passes straight through — which matters, because a shutdown signal has to be visible to workers that had not yet reached the check when it fired.

`sync.Once` is doing real work here: `close` on an already-closed channel panics, and a shutdown signal is exactly the kind of thing that gets raised twice.

## Approach

1. Close the gate instead of sending on it.
2. Leave `sync.Once` in place so a repeated `Release` cannot panic.

## Solution

```go
close(b.gate)
```

## Walkthrough

- `TestWaitBlocksUntilRelease` passes with the bug — with a single waiter, a send and a close are indistinguishable.
- `TestReleaseFreesEveryWaiter` is the discriminator: it waits until all 1_000 workers are actually at the barrier, then releases once, and reports how many got through.
- `TestLateArrivalsPassThrough` covers the other half of the close semantics — a worker arriving after the signal must not block.
- `releaseWithin` bounds `Release` itself, so the variant that blocks when nobody is waiting is reported rather than hung on.
- `TestReleaseIsIdempotent` exercises the `sync.Once`, and the goroutine settle proves the released workers really exited.

## Pitfalls

- Sending a value to signal many waiters — the defect here.
- Sending *n* values instead: you have to know *n* in advance, and late arrivals still block.
- Closing without `sync.Once`: the second `Release` panics with `close of closed channel`.
- A buffered gate to "avoid blocking Release": the send no longer blocks, and it still wakes only one worker per value.
