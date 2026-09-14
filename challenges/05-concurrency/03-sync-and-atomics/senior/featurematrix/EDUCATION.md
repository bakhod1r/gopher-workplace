# Feature Matrix

## Intuition

`RLock` is a promise, not a suggestion: "I will only read, so let other readers in beside me." `RWMutex` believes you. When `Record` takes the read lock and then increments a map entry, twenty-four goroutines are inside the same map write simultaneously — a data race, and frequently a hard `fatal error: concurrent map writes`.

The trap is that `m.exposures[flag]++` does not *look* like a write in the way `m.exposures = nil` does. It is: read the bucket, add one, store it back.

## Approach

1. Classify each method by what it does to the shared state.
2. `Enabled`, `Exposures` and `Flags` read — they keep `RLock`.
3. `Record` mutates — it needs `Lock`/`Unlock`.
4. Change nothing else; upgrading the readers would serialise the hot path this type exists to keep parallel.

## Solution

```go
func (m *Matrix) Record(flag string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.exposures[flag]++
}
```

## Walkthrough

- Every sequential case passes with the bug: one goroutine holding a read lock and writing is indistinguishable from correct behaviour.
- `TestConcurrentExposures` runs 24 recorders against 24 readers. `-race` reports concurrent writes to the map from `Record`, and the run fails.
- After the fix, each of the four flags has exactly 1200 exposures, which also proves no increment was lost to a torn read-modify-write.
- The reader goroutines exist to confirm the fix does not deadlock readers against the new writer lock.

## Pitfalls

- Assuming `++` on a map entry is atomic because it is one expression.
- "Fixing" it by making every method take `Lock` — correct but it removes all read parallelism.
- Calling `RUnlock` then `Lock` to upgrade mid-function: another writer can interleave, and `RWMutex` has no upgrade path by design.
- Moving the counter to an atomic while leaving it inside the map: `map[string]atomic.Int64` cannot be mutated in place, and the map write is still a write.
