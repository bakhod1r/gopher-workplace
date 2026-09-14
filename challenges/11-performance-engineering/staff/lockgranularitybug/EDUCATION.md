# The Critical Section That Does The Work

## Intuition

A mutex converts everything inside it into a queue. The map read, the miss counter and the store genuinely need that queue, because they touch shared state. `c.compute(key)` does not: it is a pure function of its argument. Leaving it inside the critical section means the cache's throughput is one computation at a time, and it also means the lock is held across a call into code the cache does not control — which is why a compute function that calls `Peek` deadlocks against itself.

Dropping the lock around the computation costs a possible duplicate computation on a simultaneous miss. For a side-effect-free function that is the right trade; the last writer stores the same value anyway.

## Approach

1. Release the lock as soon as the miss has been recorded.
2. Run `c.compute(key)` with no lock held.
3. Re-acquire the lock, store the result, and release it before returning.

## Solution

```go
c.mu.Unlock()
v := c.compute(key)
c.mu.Lock()
c.data[key] = v
c.mu.Unlock()
```

## Walkthrough

`TestLockIsFreeWhileComputing` passes a compute function that calls `c.mu.TryLock`. With the bug, `Get` is holding the lock, `TryLock` returns false, and the flag stays unset. `TestComputeCanReadTheCache` is worse: `Peek` blocks on a mutex the same goroutine already holds, so `Get` never returns and the 2s guard fires. `TestMissesOverlap` starts four goroutines on four distinct keys and waits for four entries into compute; the buggy cache lets exactly one in and the test reports "only 1 of 4 misses could compute at once". With the fix, all four enter, the barrier releases, `Len` is 4, and `-race` is clean because every access to `data` and `misses` still happens under the lock.

## Pitfalls

- `defer c.mu.Unlock()` at the top of `Get`: tidier, but it holds the lock across the computation just as the bug does.
- Keeping the lock "to avoid computing twice": correctness does not need it here, and the fix for genuinely expensive duplicate work is a per-key in-flight marker, not a global lock.
- Forgetting to re-acquire before `c.data[key] = v`: the map write then races every other caller, and `-race` reports it immediately.
