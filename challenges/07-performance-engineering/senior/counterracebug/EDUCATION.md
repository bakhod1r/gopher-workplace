# The Snapshot That Keeps Moving

## Intuition

A Go map is a pointer to a header. Returning it under a lock copies the pointer, not the entries — so the caller walks away holding the very map every writer is still mutating.

## Approach

1. Build a copy of the map while the lock is held and return the copy.

## Solution

```go
out := make(map[string]int, len(c.m))
for k, v := range c.m {
	out[k] = v
}
return out
```

(`maps.Clone(c.m)` is the same fix, but it needs an import added outside the
markers — and note it returns nil for a nil map, which this type never has.)

## Walkthrough

`snap := c.Snapshot()` followed by `c.Add("hits", 99)` shows the bug without any concurrency at all: `snap["hits"]` reads 100, because `snap` *is* `c.m`. Under real load the same aliasing is a data race — the exporter ranges over the map while a writer inserts, which the runtime can detect as `concurrent map read and map write` and abort the process. Copying inside the critical section makes the returned map private and the lock meaningful.

## Pitfalls

- Taking an `RWMutex` and reading under `RLock` instead: still returns the shared map, still a race.
- Copying *after* the unlock, which reads the map with no lock at all.
- Documenting "the caller must not modify the result" — a comment is not a synchronisation primitive.
