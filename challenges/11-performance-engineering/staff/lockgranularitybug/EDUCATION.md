# One Slow Load Blocks Every Other Key

## Intuition

The lock's job is to keep the map consistent. Holding it across `c.loader(k)` — a call that may take hundreds of milliseconds and touches nothing shared — turns a nanosecond critical section into a hundred-millisecond one, and the whole process queues behind it.

## Approach

1. Unlock before loading.
2. Re-lock to store, and re-check the map in case another goroutine got there first.

## Solution

```go
c.mu.Unlock()
v = c.loader(k)
c.mu.Lock()
if existing, ok := c.data[k]; ok {
	v = existing
} else {
	c.data[k] = v
}
c.mu.Unlock()
return v
```

## Walkthrough

The concurrency test starts four misses on four different keys and requires all four loaders to be running at once; with the lock held across the load, the second one never starts.

The re-check is what keeps the result consistent: two goroutines missing on the same key will both load, and without the re-check the second would overwrite the value the first already published — harmless for a pure function, not harmless for a loader that mints an id or opens a connection. Returning the value that is already in the map makes every caller agree.

If duplicate loads are genuinely unacceptable, the answer is a per-key in-flight map (or `singleflight`), not a lock held across the work.

## Pitfalls

- `defer c.mu.Unlock()` at the top, which makes the fine-grained unlock impossible to write.
- Unlocking, loading, re-locking, and forgetting the re-check — a lost update on every duplicate miss.
- Locking per key with a map of mutexes that itself needs a lock; make sure the outer critical section stays tiny.
