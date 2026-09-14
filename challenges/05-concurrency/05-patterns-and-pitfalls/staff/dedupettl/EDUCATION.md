# Dedupe TTL

## Intuition

The map already stores *when* each id was seen — and nothing ever looks at that value. Membership alone is treated as "duplicate", so the window is effectively infinite: ids are remembered until the process dies, which for a stream of millions a day is exactly what happens.

The failure is circular in a way worth noticing. The OOM kill restarts the pod, everything in flight is redelivered, and the process comes back with an empty window that suppresses none of it. Unbounded state does not merely waste memory here; it causes the duplicate storm the window exists to absorb.

Two changes make the window real: compare the stored timestamp against the TTL when deciding, and drop expired entries so the map stays bounded. Sweeping on write keeps it to one pass with no background goroutine and no second lock.

## Approach

1. Sweep expired ids out of the map first, using the injected clock.
2. Treat an id as a duplicate only if its timestamp is inside the TTL.
3. Record the current time for the id being admitted.

## Solution

```go
// Drop everything that has fallen out of the window, so the map holds at
// most one window's worth of ids.
for old, at := range w.seen {
	if now.Sub(at) >= w.ttl {
		delete(w.seen, old)
	}
}

if at, ok := w.seen[id]; ok && now.Sub(at) < w.ttl {
	return false
}

w.seen[id] = now
return true
```

## Walkthrough

- `TestDuplicatesInsideTheWindowAreDropped` passes with the bug: inside the window, "seen ever" and "seen recently" agree.
- `TestIdsExpireAfterTheWindow` is the smallest discriminator, and needs only the clock to move.
- `TestMemoryIsBounded` states the resource ceiling — 200 seconds of traffic against a 60-second window — with both an upper bound (no unbounded growth) and a lower one (it must still suppress something).
- `TestExpiryDoesNotDropLiveIds` mixes an expired id with a fresh one, which catches a sweep that clears the whole map.
- `TestConcurrentDeliveriesSuppressAllButOne` keeps the mutex honest: 500 simultaneous redeliveries, exactly one of which is new.
- Deleting from a map while ranging over it is defined behaviour in Go — entries not yet reached may or may not be visited, and deleted ones are never revisited.

## Pitfalls

- Storing timestamps and never comparing them — the defect here.
- Sweeping the whole map on every call at very large sizes: fine here, and at millions of live ids you would want buckets by time or a ring of generations.
- `now.Sub(at) > w.ttl` versus `>=`: a boundary choice worth making deliberately, since the test drives the clock exactly.
- A background eviction goroutine: correct, and it needs its own lifetime, cancellation and lock discipline for no benefit at this scale.
