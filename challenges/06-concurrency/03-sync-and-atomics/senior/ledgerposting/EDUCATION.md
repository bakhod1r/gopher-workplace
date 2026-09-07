# Ledger Posting

## Intuition

`sync.Mutex` tracks one bit, not a counter: it is either held or free. `Unlock` on a free mutex is not a harmless no-op — it is a fatal runtime error that no `recover` can catch, because the runtime cannot know which of the goroutines now inside the critical section is the legitimate one.

The planted bug is the shape this takes in real code: the function correctly registers `defer l.mu.Unlock()`, and then somebody adds an explicit `l.mu.Unlock()` before a `return` during a later edit. Both fire.

## Approach

1. Pick one discipline: deferred unlock, or explicit unlock on every path — never both.
2. Here the `defer` is right at the top and covers the early `return ErrZeroAmount` as well, so the explicit unlock before the final `return` is the redundant one.
3. Delete it and let the `defer` do its job.

## Solution

```go
func (l *Ledger) Post(e Entry) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if e.Amount == 0 {
		return ErrZeroAmount
	}
	l.entries = append(l.entries, e)
	l.balance += e.Amount
	return nil
}
```

## Walkthrough

- The very first successful `Post` unlocks, returns, and the deferred unlock then runs on an already-free mutex: `fatal error: sync: unlock of unlocked mutex`, and the whole test binary dies.
- `zero_rejected` is the only case that would survive the bug — it returns before the extra unlock, which is exactly why a suite of only error-path tests can miss this.
- `TestConcurrentPostings` shows the second symptom in a race build: with the mutex released twice, two workers can be inside `append` at once, so entries and balance diverge.
- After the fix, 32 workers post 10 each and the ledger reads exactly 320 across 32 entries.

## Pitfalls

- Mixing `defer mu.Unlock()` with a manual unlock on "just this one path".
- Believing a double unlock is benign because the code "obviously" holds the lock — the runtime disagrees, fatally.
- Replacing the mutex with a `sync.RWMutex` and hoping the mismatch disappears; `RWMutex` is equally strict.
- Wrapping the unlock in `recover` — a fatal error is not a panic and cannot be recovered.
