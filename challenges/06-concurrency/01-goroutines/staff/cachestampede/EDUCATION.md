# Cache Stampede

## Intuition

Double-checked locking is an optimisation that trades a lock for a race and usually gets away with it on x86. The Go memory model is explicit: a read that is concurrent with a write, with no happens-before edge between them, is a data race, and a program containing one has no defined behaviour at all. "It works on my machine" is not evidence; it is the absence of the failure so far.

There are two concrete failures hiding here. Two goroutines can both see `ready == false` and both call the expensive `build` — the stampede the code was written to prevent. And a reader that sees `ready == true` has no guarantee that it also sees the map that was assigned just before it: the compiler and the hardware may order those two stores as they please, so a lookup can dereference a table that is nil or partially constructed.

The fix does not need to be clever. Take the lock, decide, copy the published pointer into a local, release, and use the local.

## Approach

1. `t.mu.Lock()` unconditionally — an uncontended mutex is a couple of nanoseconds.
2. Build and set `ready` if it is not set yet.
3. Copy `t.table` into a local while still holding the lock.
4. Unlock, then read the local. The map is immutable after publication, so the read needs no lock.

## Solution

```go
// Package cachestampede — Gopher Workplace challenge.
package cachestampede

import "sync"

// RouteTable is the routing table every request goroutine consults. It is built
// on first use and never changes afterwards, so the build must happen exactly
// once no matter how many requests arrive together.
//
// The zero value is ready to use.
type RouteTable struct {
	mu    sync.Mutex
	ready bool
	table map[string]int
}

// Lookup returns the weight configured for key, building the table on first
// use. It is safe for concurrent use by any number of goroutines.
//
// Examples:
//
//	(&RouteTable{}).Lookup("eu", build) => the weight build assigned to "eu"
//	table.Lookup("missing", build)      => 0
//	1000 concurrent Lookups             => build called exactly once
func (t *RouteTable) Lookup(key string, build func() map[string]int) int {
	t.mu.Lock()
	if !t.ready {
		t.table = build()
		t.ready = true
	}
	table := t.table
	t.mu.Unlock()

	return table[key]
}
```

## Walkthrough

- The single-goroutine table cases pass with the bug in place: with no concurrency there is nothing to race against, and the fast path is simply correct.
- `TestLookupBuildsOnce` releases 64 goroutines at once through a start channel — a cold-start stampede — and each performs 2,000 lookups. The build counter comes back greater than one, and under `-race` the detector reports the unsynchronised read of `t.ready` against the write held under the mutex before the counter is even checked.
- The fixed version serialises only the decision. After the first goroutine publishes, every later call takes an uncontended lock, copies a pointer, and releases — and the map read happens outside the critical section on a map nobody will ever write again.
- Correctness of the lookups themselves is asserted inside the workers, so a fix that publishes a half-built map fails there too.

## Pitfalls

- Replacing `bool` with `atomic.Bool` but keeping `t.table` as a plain field: the flag is then race-free and the map read is still racy. Publish the *data*, not a flag about the data — `atomic.Pointer[map[string]int]` is the lock-free version.
- Using `sync.Once` and then reading `t.table` outside it. `Once.Do` provides the edge for the goroutines that go through it, which is enough — but only if every reader calls `Do`.
- Keeping the outer check "because the inner one is still there". The outer check *is* the race.
- Worrying about the cost of an uncontended mutex on the hot path. It is an atomic compare-and-swap; the map lookup next to it costs more.
- Assuming this is safe because the map is only ever written once. The write still has to be *ordered* against every read of it.
