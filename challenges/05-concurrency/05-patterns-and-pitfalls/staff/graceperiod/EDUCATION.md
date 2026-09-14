# Grace Period

## Intuition

`sync.WaitGroup.Wait` is unconditional: it returns when the counter reaches zero and never otherwise. That is the right primitive for "wait for all of it", and the wrong one for "wait for all of it, but not past the deadline someone else is holding us to".

With one handler wedged — a hung upstream call, a lock nobody releases — `Shutdown` blocks forever. The orchestrator's grace period expires, the process is SIGKILLed, and every *other* in-flight request is dropped too. One stuck request becomes a hundred failed ones.

The idiom that bounds any blocking wait is the same everywhere: perform the wait on its own goroutine, close a channel when it finishes, and `select` between that channel and a timer. The waiting goroutine outlives the timeout — it is parked on `wg.Wait()` and will exit if the handler ever finishes — which is acceptable precisely because the process is on its way out.

## Approach

1. Run `wg.Wait()` in a goroutine that closes a `drained` channel when it returns.
2. Start a timer for `grace` and defer stopping it.
3. `select`: `drained` means `nil`, the timer means `ErrDrainTimeout`.

## Solution

```go
drained := make(chan struct{})
go func() {
	s.wg.Wait()
	close(drained)
}()

timer := time.NewTimer(grace)
defer timer.Stop()

select {
case <-drained:
	return nil
case <-timer.C:
	return ErrDrainTimeout
}
```

## Walkthrough

- `TestShutdownDrainsHandlers` passes with the bug: with nothing stuck, an unbounded wait is indistinguishable from a bounded one.
- `TestStuckHandlerEndsTheGracePeriod` is the discriminator — one handler that ignores `stop` — and `shutdownWithin` reports the hang rather than reproducing it.
- The same test checks the healthy handlers still finished, so a fix that abandons the drain immediately fails.
- `TestShutdownReturnsAsSoonAsDrained` rules out `time.Sleep(grace)`: the grace period is an upper bound.
- `TestShutdownIsIdempotent` covers the second call, which is why `close(s.stop)` is wrapped in `sync.Once` — closing it twice would panic.
- `defer timer.Stop()` releases the timer on the fast path, which matters when `grace` is measured in tens of seconds.

## Pitfalls

- An unbounded `Wait` on a shutdown path — the defect here.
- `time.Sleep(grace)` then checking: always slow, and it reports nothing useful.
- `time.After` instead of a stopped timer: the timer stays armed for the whole grace period after a fast drain.
- Returning `nil` on timeout: the caller then exits believing everything was flushed.
