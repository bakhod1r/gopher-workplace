# Route Cache

## Intuition

`RWMutex` has two modes and they mean opposite things. `RLock` says "I only read — let other readers in with me." `Lock` says "I mutate — keep everybody out." Taking `RLock` around a map write tells the runtime a lie: several writers hold the read lock simultaneously, all write the same map, and the result is a data race and, often, `fatal error: concurrent map writes`.

Nothing in the type system stops this, because `RLock` and `Lock` have identical signatures. The invariant lives in your head or in a review.

## Approach

1. Ask, per critical section, whether the shared state is mutated.
2. `Install` mutates `t.routes`, so it needs the exclusive `Lock`/`Unlock` pair.
3. `Lookup` and `Len` only read, so they correctly keep `RLock` — do not "fix" them too, or you lose all read concurrency.

## Solution

```go
func (t *Table) Install(path, backend string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.routes[path] = backend
}
```

## Walkthrough

- `TestConcurrentRollout` runs 24 installs and 24 lookups from one starting gate. With `RLock`, several installers are inside the map write at once: `-race` reports a write/write data race, and the run frequently dies with `concurrent map writes`.
- Both single-threaded tests pass with the bug — the shape of a lock bug is that correctness under one goroutine proves nothing.
- After the fix, the final assertions read back every one of the 24 routes, proving no write was lost to a torn map.
- `Len() == writers+1` catches an overzealous "fix" that made `Install` append rather than replace.

## Pitfalls

- Upgrading by calling `RUnlock` then `Lock` mid-function: another writer can slip in between, so the state you validated under the read lock is stale.
- Making everything `Lock` "to be safe": correct, but it serialises the read path this type exists to keep parallel.
- Assuming a map write is "atomic enough" because it is one line — it is a hash lookup, possible growth, and a store.
- Trusting a green single-threaded suite; only `go test -race` with real contention can see this class of bug.
