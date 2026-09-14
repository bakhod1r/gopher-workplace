# Shrinking The Pool Adds Workers Instead Of Removing Them

## Intuition

Each worker captures the generation it was started in and selects on that generation's `stop` channel. Assigning a fresh generation to `p.gen` changes only which channel *future* workers watch. The running ones keep watching a channel that is now unreachable and will never be closed, so they never return — and they keep pulling jobs off the shared queue.

## Approach

1. Retire the current generation first: close its stop channel and wait for its workers to leave.
2. Only then install the new generation and start its workers.

## Solution

```go
func (p *Pool) Resize(n int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.retireLocked()
	p.gen = &generation{stop: make(chan struct{})}
	p.size = n
	p.startLocked(n)
}
```

`retireLocked` closes the generation's channel and waits on its `WaitGroup`, so `Resize` returns with the old workers gone rather than merely told to go.

## Walkthrough

The buggy line looks like a generation swap, and every surface signal agrees with it: `Size` reports the new number, jobs keep running, and nothing errors. What it does not do is end anything. `TestShrunkPoolHoldsTheNewConcurrencyCeiling` pins the throughput half — after `New(4); Resize(1)` the observed peak is 2 or more, because the retired workers are still taking jobs. `TestEveryResizedGenerationIsRetired` pins the lifetime half: `Close` closes the current generation and waits for every worker the pool has started, so with leaked generations it never returns, and the three-second guard in `closeWithin` turns that hang into a failure instead of a stalled test binary.

Waiting inside `Resize` is what makes the ceiling deterministic. Without the wait, a worker that has already been signalled can still win the `select` against a job that arrives a moment later, and the pool exceeds its new size for as long as that takes.

## Pitfalls

- Signalling with a `bool` field or a counter instead of a closed channel, which a worker parked in `select` never observes.
- Closing the stop channel but returning before the workers have left, which leaves the ceiling briefly wrong — and reports a shutdown that has not happened.
- Reusing one stop channel across generations, so the second resize closes an already-closed channel and panics.
