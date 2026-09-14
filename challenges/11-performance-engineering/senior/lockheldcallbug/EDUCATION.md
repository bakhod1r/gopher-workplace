# The Lock That Outlives The Snapshot

## Intuition

Copying the entries under the lock buys you the right to release it immediately. `defer` throws that away: it schedules the unlock for when `Range` returns, which is after every callback has run.

## Approach

1. Unlock right after the snapshot, without deferring.

## Solution

```go
r.mu.Unlock()
```

## Walkthrough

With the `defer`, a callback that calls `r.Get` blocks on a mutex its own goroutine holds — a self-deadlock — and a callback that merely takes a millisecond multiplies the critical section by the number of entries. Unlocking on the spot makes the critical section the copy loop alone, which is what the snapshot was for. Nothing between the unlock and the return can panic on shared state, because after the copy there is no shared state left in play.

## Pitfalls

- Keeping the `defer` and adding an explicit `Unlock` as well: the deferred one then unlocks an unlocked mutex and panics.
- Replacing the mutex with an `RWMutex` and calling the callback under `RLock`; readers no longer block each other, but a re-entrant `Set` still deadlocks.
- Handing the callback the live map instead of a snapshot to "avoid the copy", which trades the lock problem for a data race.
