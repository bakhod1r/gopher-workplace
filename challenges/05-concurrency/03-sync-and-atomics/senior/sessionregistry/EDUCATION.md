# Session Registry

## Intuition

A mutex protects a critical section, and a critical section has exactly as many exits as the function has `return` statements. Hand-written `Unlock` calls have to cover all of them; `defer` covers them by construction. The planted bug is the classic: the early return for the "session not found" branch walks out still holding the lock, and the next goroutine to call `Add` or `Touch` blocks forever.

The cruelty of this bug is the blast radius. The request that leaked the lock succeeds and returns 401 as designed. The request that *breaks* is the next one, which did nothing wrong.

## Approach

1. Find every exit from the critical section — here the miss branch and the success path.
2. Either unlock on the miss branch too, or replace all of it with `defer r.mu.Unlock()` right after `Lock`.
3. `defer` is the version that survives a future edit adding a third exit.

## Solution

```go
func (r *Registry) Touch(id string) (*Session, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	s, ok := r.sessions[id]
	if !ok {
		return nil, false
	}
	s.Hits++
	return s, true
}
```

An explicit unlock on both paths is equally correct:

```go
	r.mu.Lock()
	s, ok := r.sessions[id]
	if !ok {
		r.mu.Unlock()
		return nil, false
	}
	s.Hits++
	r.mu.Unlock()
	return s, true
```

## Walkthrough

- `TestRegistryUsableAfterMiss` calls `Touch("expired")` first, which is the leak, then runs `Add` in a goroutine and waits with a two-second bound. With the bug, `Add` blocks on `Lock` forever and the bounded wait reports the deadlock instead of hanging the suite.
- The table test wraps each `Touch` in its own goroutine for the same reason: a miss must return, not park.
- `TestConcurrentMissesAndHits` mixes both outcomes across 32 goroutines — with the bug, the first miss wedges every goroutine behind it.
- The `Len() == 1` assertions confirm the fix did not turn the miss branch into an insertion.

## Pitfalls

- Unlocking on the error path but returning *before* it in a later edit — the reason `defer` is the standard answer.
- Calling `defer r.mu.Unlock()` and *also* unlocking explicitly: that is a double unlock, a fatal runtime error rather than a deadlock.
- "Fixing" it by dropping the lock entirely: `s.Hits++` and the map read then race.
- Testing a deadlock with a plain synchronous call — the test hangs until the framework timeout instead of failing with a message.
