# Startup Readiness Barrier

## Intuition

Within one goroutine, a plain variable that nothing in that goroutine writes is constant — and the compiler is entitled to act on that. `for !r.ready { runtime.Gosched() }` may therefore be compiled into a single load followed by an infinite loop. The bug is not that the write is slow to propagate; it is that the read may never happen again.

## Approach

1. The flag is written by one goroutine and read by others: it needs to be atomic.
2. Change the field to `atomic.Bool`.
3. `Mark` stores, `IsReady` loads; `Await`'s loop then re-reads on every iteration by construction.

## Solution

```go
type Readiness struct {
	// CHANGE CODE BELOW THIS LINE
	ready atomic.Bool
}

func (r *Readiness) Mark() {
	r.ready.Store(true)
}

func (r *Readiness) IsReady() bool {
	return r.ready.Load()
}

// CHANGE CODE ABOVE THIS LINE
```

## Walkthrough

With the plain bool, `-race` reports the unsynchronised write in `Mark` against the reads in `Await` the first time both run — which is every startup. The subtler failure is the one that survives the race detector's absence: with optimisations and an inlined `IsReady`, the load can be hoisted out of the spin loop, and the worker never sees readiness at all. `atomic.Bool` makes each iteration a real load with acquire semantics, so the mark is observed, and the store in `Mark` releases everything the marker did before it — the warmed caches the workers are about to use.

## Pitfalls

- Adding a mutex to `IsReady` only: it does not pair with the plain write in `Mark`, so the race stands.
- Keeping the plain bool and adding `runtime.Gosched` "to force a reload" — scheduling has nothing to do with the compiler's view of the variable.
- Spinning without a yield at all on a single-P runtime: correct with atomics, and it can still starve the marker.
- For a wait longer than microseconds, prefer a channel close or `sync.WaitGroup`; spinning burns a core.
