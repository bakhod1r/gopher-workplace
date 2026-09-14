# Quota Ledger

## Intuition

A lock leak is a bug you cannot see at the call site that causes it. `Reserve` returns `false` exactly as designed, the caller sends a `429`, the request finishes. Every *subsequent* caller — a different tenant, a different endpoint, a health check — blocks forever on `l.mu.Lock()`, and the stack traces all point at the innocent.

The distinguishing feature of this class of bug is that the leak is on a branch the author thought of as exceptional. Quota rejections are not exceptional; they are most of the traffic for the tenant that matters.

## Approach

1. Enumerate the exits: the over-limit `return false` and the final `return true`.
2. Either unlock on both, or hoist a single `defer l.mu.Unlock()` directly after `Lock`.
3. `defer` is preferred: the next person to add a branch cannot get it wrong.

## Solution

```go
func (l *Ledger) Reserve(tenant string, n int) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.used[tenant]+n > l.limit {
		return false
	}
	l.used[tenant] += n
	return true
}
```

## Walkthrough

- `TestLedgerUsableAfterRejection` reserves over the limit first, then asks a *different* tenant to reserve, inside a goroutine with a three-second bound. With the bug, that second call never returns and the test reports the deadlock.
- The table test wraps every `Reserve` in a goroutine for the same reason — `over_limit_rejected` would otherwise wedge the run at the first rejection.
- `TestConcurrentTenants` sets the limit to exactly half the workers, so 16 reservations succeed and 16 are refused; with the bug the very first refusal freezes the other 31 goroutines.
- The `Used` assertions confirm a rejected reservation books nothing, catching a "fix" that unlocks by falling through into the booking.

## Pitfalls

- Unlocking on the error branch but forgetting the one added next quarter — the argument for `defer`.
- Adding `defer l.mu.Unlock()` while leaving the explicit unlocks in place: that is a double unlock and a fatal error.
- Reading `l.used[tenant]` before taking the lock "just to check quickly" — a data race, and a check that is stale by the time you act on it.
- Testing rejection paths only single-threaded, where a leaked lock is invisible until something else needs it.
