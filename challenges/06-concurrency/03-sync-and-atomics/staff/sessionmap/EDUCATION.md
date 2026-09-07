# Session Activity Store

## Intuition

`RLock` does not mean "I promise to read"; it means "admit me along with every other reader". Taking it and then writing is strictly worse than taking no lock at all, because it looks synchronised: several goroutines are inside the critical section *by design*, all mutating the same map.

## Approach

1. Classify what `Touch` does: `s.sessions[id]++` reads and writes the map.
2. A write must exclude every other accessor.
3. Take the exclusive lock: `Lock`/`Unlock`.

## Solution

```go
func (s *Store) Touch(id string) {
	// CHANGE CODE BELOW THIS LINE
	s.mu.Lock()
	defer s.mu.Unlock()
	// CHANGE CODE ABOVE THIS LINE

	s.sessions[id]++
}
```

## Walkthrough

Under the pressure test, sixteen goroutines hold the read lock simultaneously and all write to the same map. Two things go wrong at once: increments are lost, because `++` is a read-modify-write that several goroutines perform from the same starting value, and the map's internal structure is mutated concurrently — Go's runtime detects that and aborts the process, or `-race` reports it first. With the exclusive lock, each increment is serialised, the reaper's `Total` still shares the read lock with `Hits`, and the 100_000 touches add up exactly.

## Pitfalls

- Making the value an `atomic.Int64` while keeping `RLock`: the counter is then safe and the *map* is still mutated concurrently on first touch.
- Splitting into "read then write if missing": two critical sections, and the entry can appear between them.
- Reaching for `sync.Map` reflexively: it suits stable key sets with hot values, and here the plain map plus the right lock is simpler and faster.
- Holding the write lock over slow work; keep the critical section to the increment.
