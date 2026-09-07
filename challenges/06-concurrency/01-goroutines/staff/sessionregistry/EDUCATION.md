# Session Registry

## Intuition

`RWMutex` divides the world into readers and writers, and the whole point of the read lock is that *many goroutines hold it simultaneously*. So a critical section taken with `RLock` is not a critical section at all with respect to other readers — it is only protected from writers.

`r.seen[session]++` is a read-modify-write of a map bucket. Running it under `RLock` means thirty-two goroutines are mutating the same map at the same time with nothing between them. Two failures follow. Sightings are lost, because two workers read the same count and store the same incremented value. And Go's map implementation detects concurrent writes and calls `fatal error: concurrent map writes`, which is not a panic: it does not unwind, `recover` cannot see it, and the process is gone.

The fix is the one-word one, and it is not a lock upgrade — Go has no such thing.

## Approach

1. Take the write lock in `Touch`: `r.mu.Lock()` / `defer r.mu.Unlock()`.
2. Leave `Count` on `RLock`, which is what the `RWMutex` is there for: concurrent readers still run in parallel, and now they are genuinely excluded from the writer.

## Solution

```go
// Package sessionregistry — Gopher Workplace challenge.
package sessionregistry

import "sync"

// Registry counts how often each session has been seen by the edge fleet. Every
// request handler touches it concurrently, so reads are cheap and writes are
// rare — which is why it is guarded by an RWMutex.
//
// The zero value is not usable; call NewRegistry.
type Registry struct {
	mu   sync.RWMutex
	seen map[string]int
}

// NewRegistry returns an empty registry ready for concurrent use.
func NewRegistry() *Registry {
	return &Registry{seen: make(map[string]int)}
}

// Touch records one more sighting of the session.
//
// Examples:
//
//	r.Touch("s1"); r.Count("s1") => 1
//	r.Touch("s1"); r.Touch("s1"); r.Count("s1") => 2
//	r.Count("never-seen")        => 0
func (r *Registry) Touch(session string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.seen[session]++
}

// Count reports how often the session has been touched.
func (r *Registry) Count(session string) int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.seen[session]
}
```

## Walkthrough

- The sequential table cases pass with the bug in place: one goroutine holding a read lock and mutating a map is indistinguishable from correct code.
- `TestRegistryUnderLoad` releases 32 workers through a start channel and has them perform 131,072 touches over 16 sessions. Under `-race` the detector reports concurrent writes to the map immediately; without it, the counts come back low, and the run may instead die with the runtime's fatal map check.
- With `Lock`, `Touch` is serialised — that is the price of a shared counter — while `Count` keeps its read lock and any number of readers still proceed in parallel.
- The assertion checks each session's exact count *and* the grand total, so a fix that serialises correctly but drops a bucket is caught too.

## Pitfalls

- Taking `RLock`, noticing the value needs updating, and then taking `Lock` inside it. That is a lock upgrade; `RWMutex` does not support it and it deadlocks the moment a second writer is waiting.
- Switching `Count` to `Lock` as well. Correct, but it throws away the reason for using an `RWMutex` at all.
- Replacing the map with `sync.Map` and calling `Load` then `Store`: goroutine-safe, and still a lost update, because that pair is not an atomic read-modify-write.
- Assuming a wrong count is the worst outcome. `concurrent map writes` is a process-level fatal error, and it takes every in-flight request with it.
- Sharding the map to reduce contention before establishing correctness. Shard later, with a benchmark; take the write lock now.
