# Metric Snapshot

## Intuition

A `sync.Mutex` is not a property of a *value*, it is a piece of state at an *address*. Two goroutines are synchronised only when they lock the same memory. Copy a struct that contains a mutex and you have manufactured a second, independent lock — locking it excludes nobody.

The planted bug copies the gauge slice first and then dutifully locks each copy. Every lock/unlock pair executes, the code reads defensive and correct, and the actual read of the shared counter happened earlier, inside `copy`, with no lock held at all.

Note that `go vet` catches the obvious spellings of this mistake — `g := *ptr`, value receivers, passing a lock-bearing struct by value — but a bulk `copy` of a slice slips through. The tool is a net, not a proof.

## Approach

1. Drop the intermediate copy entirely.
2. Iterate by index and take a *pointer* to each element: `g := &r.gauges[i]`.
3. Lock that gauge, read `g.n` into the output slice, unlock, move on.
4. The output is a slice of plain `int64` — values, no locks, safe to hand out.

## Solution

```go
func (r *Registry) Snapshot() []int64 {
	out := make([]int64, len(r.gauges))
	for i := range r.gauges {
		g := &r.gauges[i]
		g.mu.Lock()
		out[i] = g.n
		g.mu.Unlock()
	}
	return out
}
```

## Walkthrough

- Every sequential case passes with the bug in place: with no writer running, an unsynchronised read returns the right number.
- `TestScrapeDuringTraffic` runs 16 writers against 2 scrapers. The detector reports the read inside `copy` racing with `g.n += delta` in `Add`, and the run fails.
- After the fix, the final snapshot is exact — 8 writers per series × 400 adds — proving no update was lost or read torn.
- `Add` was correct all along: it takes `&r.gauges[i]`, which is the pattern `Snapshot` needed to mirror.

## Pitfalls

- Locking a copy and believing the lock did something — the most common form of this bug in review-passed code.
- Ranging with a value variable (`for _, g := range r.gauges`), which copies each element on every iteration; `go vet` does flag this one.
- Returning `[]Gauge` from a public method, which copies the locks into the caller's world.
- Taking one registry-wide lock instead: correct, but it re-introduces the contention the per-series locks exist to avoid.
