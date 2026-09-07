# Ticker Context

## Intuition

`for range ticker.C` reads until the channel is closed — and `time.Ticker` never closes its channel. Not on `Stop`, not ever; `Stop` merely stops new ticks being delivered. So this loop has exactly one exit: none. The poller keeps probing until the process is killed, and a shutdown that politely waits for it waits forever.

A periodic loop needs cancellation as a peer of the tick, not as something checked around it. `select` on `ticker.C` and `ctx.Done()` gives the loop the exit it lacks, and reacts between ticks rather than after the next one.

Note what is already right: `defer ticker.Stop()` is correct and necessary — an unstopped ticker keeps a runtime timer alive — but it is not the exit, which is exactly why the defect survives a review that checks for it.

## Approach

1. Replace the range with a `for { select { … } }`.
2. Take the tick arm to run `check`.
3. Return the count from the `ctx.Done()` arm.

## Solution

```go
for {
	select {
	case <-ticker.C:
		check()
		checks++
	case <-ctx.Done():
		return checks
	}
}
```

## Walkthrough

- Every call in the test file is bounded by `pollWithin` or an explicit `select` with a timeout, because the failure mode is a loop that never ends.
- `TestPollChecksUntilTheDeadline` fails on the bug immediately, and also guards the fix against returning without ever checking.
- `TestCancelStopsThePoller` asserts the *silence* afterwards: no further checks once `Poll` has returned, which catches a fix that leaks a goroutine still ticking.
- `TestFleetOfPollersDrains` is the scale form — 300 pollers, one shutdown — plus a goroutine settle.
- `TestAlreadyCancelledContextPollsNothing` pins the degenerate case: with `ctx` already done, `select` may still pick a ready tick arm, so the interval in that test is short and the assertion is on the count being zero, which the `Done` arm guarantees because no tick has fired yet.

## Pitfalls

- `for range ticker.C` in cancellable code — the defect here.
- Checking `ctx.Err()` after `check()` returns: the poller then reacts one full interval late, which for a minute-long interval is a minute of shutdown.
- Dropping `defer ticker.Stop()` while adding the select: the loop exits and the runtime timer stays armed.
- `time.Tick` instead of `NewTicker`: the ticker can never be stopped at all, so it leaks by construction.
