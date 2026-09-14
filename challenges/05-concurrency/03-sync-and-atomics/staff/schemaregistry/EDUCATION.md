# Lazy Schema Registry

## Intuition

The pattern is called *double*-checked locking because the second check is the one that does the real work. The first check is an optimisation — skip the mutex once the value exists. The second is the correctness argument: by the time you hold the lock, someone else may already have initialised, and you must look again before doing it yourself.

## Approach

1. Note the fast-path check before the lock.
2. Note that nothing re-checks after the lock is acquired.
3. Re-check under the lock and return the stored schema if it is there.

## Solution

```go
	r.mu.Lock()
	defer r.mu.Unlock()

	// CHANGE CODE BELOW THIS LINE
	if s := r.schema.Load(); s != nil {
		return s
	}

	s := load()
	// CHANGE CODE ABOVE THIS LINE

	r.schema.Store(s)
	return s
```

## Walkthrough

Goroutine A finds nothing, takes the lock, and starts compiling. Goroutine B passed the fast-path check a moment earlier — also nothing — and is now queued on the mutex. A stores the schema and unlocks. B acquires the lock and, in the buggy version, immediately calls `load` again: the registry service gets a second identical compile, and the pointer it stores replaces the one other goroutines may already be using. With the second check, B observes the stored pointer and returns it. Under 100_000 concurrent calls this is the difference between one compilation and one per waiting goroutine.

## Pitfalls

- Relying on the fast path alone by widening the window ("the race is unlikely"): the mutex makes the duplicate *certain*, not unlikely, for anyone queued behind the first caller.
- Re-checking with a plain field read instead of `r.schema.Load()` — correct under the lock, but the same field is read lock-free elsewhere, so it must stay atomic.
- Replacing the whole thing with `sync.Once` while keeping the per-call `load` parameter: `Once` would pin the first caller's function for ever, which is a different contract.
- Storing before loading, or storing outside the lock, which lets two schemas exist briefly and callers disagree about which is current.
