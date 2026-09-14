# The Read Lock Taken Twice

## Intuition

`Get` is a complete read path: it takes `RLock` itself. Calling it from inside
`Total`, which already holds `RLock`, asks the same goroutine to acquire the
read lock twice. That is legal only while no writer is waiting. Go's `RWMutex`
gives writers priority, so a `Lock` that arrives between the two acquisitions
blocks the second `RLock` — and the writer is itself waiting for the first
`RLock` to be released. Neither can proceed.

## Approach

1. Notice that `Total` is already inside the critical section.
2. Read the map directly instead of going back through the public accessor.

## Solution

```go
sum += r.m[k]
```

## Walkthrough

The registry holds 50 endpoints valued 0 to 49, so `Total` is 1225. The test
hook fires on the first key, starts a goroutine that calls `Set`, and waits
100ms so that goroutine is parked in `mu.Lock()`. The reader then reaches
`r.Get(k)`, which calls `mu.RLock()`. Because a writer is queued, that call
blocks. The writer is waiting for the reader's outer `RUnlock`, which is
deferred until `Total` returns. The 2s `select` fires and the test reports the
deadlock instead of hanging the suite. Reading `r.m[k]` directly acquires
nothing: the loop finishes, the deferred `RUnlock` runs, and the writer goes
through.

## Pitfalls

- Releasing the outer lock before the loop and re-taking it per key — the sum
  is no longer a consistent snapshot, and writes can land mid-scan.
- Switching the outer lock to `mu.Lock()` — it removes the deadlock by making
  the nested `RLock`... still block, because `RLock` cannot be taken while the
  write lock is held. Same wedge.
- Copying `r.m` into a local map first — correct, but it allocates a whole map
  per aggregate call on the hottest read path in the service.
