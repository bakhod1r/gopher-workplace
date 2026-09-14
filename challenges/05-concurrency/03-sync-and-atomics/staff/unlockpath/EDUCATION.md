# Unlock Path

## Intuition

The unlock at the bottom of `Put` covers exactly one exit: the successful one. The `return ErrTooLarge` in the middle walks out of the function still holding the mutex, and nothing ever gives it back. The next caller — any caller, including `Bytes()` on the status page — parks forever.

What makes this class of defect dangerous is how it presents. There is no panic, no error, no log line, no metric. The process is up, healthy by every liveness check that does not touch the cache, and completely stuck.

`defer c.mu.Unlock()` written immediately after `c.mu.Lock()` makes the problem structurally impossible: it covers early returns that exist today, early returns added later by someone who never read this file, and panics.

## Approach

1. Put `defer c.mu.Unlock()` directly under `c.mu.Lock()`.
2. Delete the manual unlock at the end.
3. Every path — store, reject, or panic — now releases the lock.

## Solution

```go
c.mu.Lock()
defer c.mu.Unlock()

if size > c.limit {
	return ErrTooLarge
}

if old, ok := c.entries[key]; ok {
	c.bytes -= old
}
c.entries[key] = size
c.bytes += size

return nil
```

## Walkthrough

- Every wait in the test file is bounded by `within`, because the failure mode is a permanent block — a test suite must report a deadlock, not reproduce it.
- `TestPutStoresAndRejects` already trips over the defect on the operation *after* the rejection, which is the honest shape of the bug: the rejected call itself returns normally.
- `TestCacheSurvivesRejections` states the contract directly: a rejection is ordinary traffic and the cache must remain live.
- The load test mixes accepted and rejected entries across 32 writers and then pins `Len()` and `Bytes()`, so a "fix" that unlocks twice (which panics with `unlock of unlocked mutex`) or skips the accounting also fails.
- `Bytes()` and `Len()` already use `defer` — the contrast with `Put` is the visible clue.

## Pitfalls

- Manual `Unlock` with more than one return path — the defect here.
- Adding a second `c.mu.Unlock()` before the early return: correct today, and it breaks the moment a third return appears; it also panics if the two ever both run.
- Avoiding `defer` for performance: `defer` is a few nanoseconds and this function does map work; the trade is not close.
- Unlocking inside an `if` branch that itself returns early — the same defect one level deeper.
