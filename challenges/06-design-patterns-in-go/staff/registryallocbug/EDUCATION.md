# A Sorted Copy Per Request

## The bug

`Lookup` builds a sorted slice of every registered name — on every call — and then
binary-searches it:

```go
names := r.sortedNamesLocked()          // make + copy + sort, per lookup
i, found := slices.BinarySearch(names, name)
```

The map it is guarding is already a hash table with O(1) lookup. The function
allocates an `[]string` of `len(r.codecs)`, sorts it in O(n log n), and uses it to
answer a question `r.codecs[name]` answers directly.

## Why it looks correct

Everything in it is a *good* technique. Binary search is the fast search. Sorting
gives deterministic behaviour. `sortedNamesLocked` is factored out and reused by
`Names`, which looks like careful engineering — one place that knows how to
enumerate the registry.

The results are right, too: every test that asserts *what* `Lookup` returns
passes. And on a laptop with four codecs the cost is invisible; the profile only
sharpens as teams register more, so the regression arrives spread over many
releases and correlates with nothing.

The tell is the shape of the cost. Per lookup: one allocation plus a sort whose
size is the registry's, so per-request latency is a function of how much
configuration the process has — a coupling nobody would accept if they saw it
written down.

## The fix

Ask the map:

```go
func (r *Registry) Lookup(name string) (Codec, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	c, ok := r.codecs[name]
	return c, ok
}
```

Two lines, zero allocations, O(1), and identical results. `sortedNamesLocked` can
stay for `Names`, where sorting is the point and the call is rare — or be folded
back into `Names` now that it has one caller.

A map read of a string key does not allocate: the key is not copied, and the
returned interface value is already boxed in the map.

## Walkthrough

`TestLookupCostDoesNotGrowWithTheRegistry` measures allocations per `Lookup` at 32
and 512 codecs. With the bug, both exceed the ceiling and the 512 case is worse —
one allocation per call, plus a sort 16 times larger. With the fix both report 0,
and the comparison between them is trivially satisfied.

The comparison matters as much as the ceiling. An implementation that caches the
sorted slice and rebuilds it on registration would pass the ceiling; measuring two
sizes is what pins the *scaling* property rather than one machine's number.

`TestMissingLookupIsAlsoAllocationFree` covers the path people forget. Under the
bug a miss is exactly as expensive as a hit — the whole slice is built before the
search fails — and misses are common when names come from request headers.

`TestConcurrentLookups` is not about allocation. Under the bug every lookup does
real work while holding `RLock`, so readers stop being cheap and the read lock's
whole advantage evaporates; the correctness assertion just makes sure the fix did
not trade allocations for a race.

## Pitfalls

- Caching the sorted slice in a field and rebuilding it on `Register`: passes the
  ceiling, adds invalidation logic, and still binary-searches a map.
- `slices.Contains(r.Names(), name)` — the same bug with a worse constant.
- Keeping the sort but hoisting it outside the lock: the allocation is still per
  request, and now the snapshot can be stale.
- Switching to `sync.Map` "for speed": it changes the concurrency profile, not the
  fact that the current code sorts.
- Returning `r.codecs[name], true` without the comma-ok, so a miss yields a nil
  `Codec` that panics one layer up.
- Measuring with a benchmark instead of `AllocsPerRun` and eyeballing ns/op —
  allocation count is the stable signal; wall time on CI is not.
