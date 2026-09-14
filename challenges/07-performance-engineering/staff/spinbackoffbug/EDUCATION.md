# The Spin Wait That Never Yields

## Intuition

A spin wait is only cheap when the thing you are waiting for is running on another processor. With one processor, the spinner and the opener compete for the same P, and a loop that never yields wins that competition until the runtime steps in. The waiter is not waiting — it is preventing.

## Approach

1. Notice that the loop already maintains a `spins` counter and that `Backoff` already exists and takes exactly that counter.
2. Call `Backoff(spins)` in the loop body instead of discarding the count.
3. `Backoff` yields on every sixteenth spin, so the fast case (the flag is already set, or set within a handful of spins) still costs no context switch, while a long wait releases the processor.

## Solution

```go
for !g.ready.Load() {
	spins++
	Backoff(spins)
}
```

## Walkthrough

With `GOMAXPROCS(1)`, the test starts a waiter goroutine and an opener goroutine that waits for the waiter to be spinning. The waiter enters `Await`, and with `_ = spins` in the loop it never parks and never yields. The opener is runnable but never scheduled. Only Go's asynchronous preemption, roughly 10ms later, takes the P away — by then the waiter has burned around 32 million spins, which is what the test reports.

With `Backoff(spins)`, the sixteenth iteration calls `runtime.Gosched`, the opener runs, sets the flag, and the waiter observes it on its next load. The measured spin count is well under 100, comfortably inside the 5000 ceiling.

## Pitfalls

- `time.Sleep(time.Millisecond)` in the loop "fixes" the CPU burn but adds a millisecond of latency to the common case, which is the reason the spin wait was written in the first place.
- Calling `runtime.Gosched()` unconditionally on every spin turns the hot path into a scheduler round trip per iteration; `Backoff` yields only every sixteenth spin for that reason.
- Widening the ceiling in the test instead of yielding: the number is measuring a burned core, not an arbitrary threshold.
