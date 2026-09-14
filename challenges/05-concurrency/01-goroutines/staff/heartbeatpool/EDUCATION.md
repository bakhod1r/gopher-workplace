# Heartbeat Pool

## Intuition

The planted defect is a check-then-act race written in channels:

```go
select {
case <-p.done:
	return
default:
}
p.beats <- b        // ← nothing cancels this
```

The poll answers a question about the past. Once the goroutine falls through to the send it is committed: on an unbuffered channel that send parks until a receiver arrives, and if the consumer has walked away, none ever will. `Stop` closes `done`, but a goroutine already parked in a send never looks at `done` again — `wg.Wait()` blocks forever and the whole teardown hangs.

The fix is not a better check. It is making cancellation an *arm of the blocking operation*, so the runtime picks whichever becomes possible first.

## Approach

1. Delete the poll — it can never be tight enough.
2. Put the send and the cancel in one `select`.
3. Return on the cancel arm, leaving `defer p.wg.Done()` to release the pool.

## Solution

```go
select {
case p.beats <- b:
case <-p.done:
	return
}
```

## Walkthrough

- `TestDrainedPoolDeliversEveryBeat` passes with the bug in place: a live consumer means every send completes, so the poll is never load-bearing.
- `TestStopReturnsWhenNobodyIsDraining` is the discriminator — 10 beats are read, then the stream is abandoned and the remaining reporters are all parked in a send.
- Every wait is bounded. `stopWithin` runs `Stop` on a side goroutine and fails on timeout, so a hung teardown is reported as a failure rather than hanging the suite.
- The pressure test runs 20 rounds of 100 reporters with 10_000 beats each and settles on the goroutine count — a leak of a few parked reporters per round is invisible at one round and obvious at twenty.

## Pitfalls

- Making `beats` buffered "so the send cannot block": it only moves the hang to when the buffer fills.
- Draining `beats` inside `Stop` to unstick the reporters — that races with a legitimate consumer and can deliver beats after teardown.
- Closing `beats` before `wg.Wait()`: reporters still running would then send on a closed channel and panic.
- Dropping `sync.Once`: a second `Stop` would close `done` twice and panic.
