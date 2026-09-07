# Catalog Index

## Intuition

Splitting one lock into two is how you stop a background job from blocking the write path — and it is also how you introduce deadlock. With one mutex there is no ordering question. With two, every function that takes both must take them in the *same* order, forever, or two goroutines will each hold what the other needs.

Here `Put` takes catalogue-then-index and `Reindex` takes index-then-catalogue. Run them together and the import pipeline and the reindex job each hold half of what they need. Nothing times out, nothing panics; the service simply stops.

The fix is not finer locking or a retry — it is a convention: *catalogue before index, everywhere*.

## Approach

1. Pick a global order for the two mutexes. `catMu` before `idxMu` is already what `Put` does, so adopt it.
2. Make `Reindex` follow the same order.
3. Keep both locks for the whole rebuild, so the index cannot be replaced from a catalogue that changed halfway through.

## Solution

```go
func (s *Store) Reindex() {
	s.catMu.Lock()
	defer s.catMu.Unlock()
	s.idxMu.Lock()
	defer s.idxMu.Unlock()

	rebuilt := map[string][]string{}
	for sku, category := range s.entries {
		rebuilt[category] = append(rebuilt[category], sku)
	}
	for _, skus := range rebuilt {
		sort.Strings(skus)
	}
	s.index = rebuilt
}
```

## Walkthrough

- Every sequential case passes with the bug: a single goroutine takes both locks in whatever order it likes and never waits for itself.
- `TestImportDuringReindex` runs 2000 imports against 2000 reindexes. The buggy version wedges almost immediately, and the five-second bound turns that into a named failure rather than a hung run.
- The assertions after the join check that nothing was lost: 2000 catalogue entries, and 2000 SKUs across the four categories after a final rebuild.
- Note that `defer` unlocks in reverse order, which is harmless — deadlock is about acquisition order, not release order.

## Pitfalls

- Documenting the order in a comment and not enforcing it in review: the next function added takes them the other way round.
- Dropping `catMu` before taking `idxMu` to "avoid holding two locks": the index is then rebuilt from a catalogue that is being mutated.
- Using `TryLock` with a retry: it dodges the deadlock and adds livelock plus wasted rebuilds.
- Merging back to one mutex: correct and simple, but it reinstates exactly the blocking the split was introduced to remove.
