# Connection Lease

## Intuition

`Put` trusts its caller to return each lease exactly once, and callers do not. A retry path plus a deferred cleanup is enough for the same lease to come back twice — and each `Put` appends the id to the free list, so the pool now believes it owns a connection that does not exist.

Nothing fails locally. The pool simply hands out more connections than the database allows, and the database starts refusing connections for every service in the fleet.

The fix is to make the pool the authority on its own invariant: put the "already returned" state on the lease, check it under the mutex, and make the second `Put` a no-op. Because the flag is read and written inside the same critical section as the free list, two concurrent `Put`s of the same lease cannot both get through.

## Approach

1. Ignore a nil lease and one already marked returned.
2. Mark it returned.
3. Append the id and signal a waiter as before.

## Solution

```go
if l == nil || l.returned {
	return
}
l.returned = true

p.freeIDs = append(p.freeIDs, l.ID)
p.free.Signal()
```

## Walkthrough

- `TestGetAndPutRoundTrip` passes with the bug: careful callers never expose it.
- `TestDoublePutDoesNotCreateConnections` is the smallest discriminator — one lease, two returns, one connection invented.
- `TestCeilingHoldsUnderCarelessCallers` measures the consequence with a concurrency gauge: 2_000 double-returning callers against a capacity of 4.
- `TestSingleConnectionSerialises` is the sharpest form, where any overlap at all is a failure.
- `TestWaitersAreWokenKeepsThePoolLive` guards the fix from over-correcting: a `Put` that returns early must still signal for genuine returns.
- The `returned` field is unexported, so callers cannot clear it; the pool remains the only writer.

## Pitfalls

- Trusting callers to balance `Get` and `Put` — the defect here.
- Checking the flag outside the mutex: two concurrent `Put`s both read `false` and both append.
- Capping the free list at `capacity` instead: it hides the double return, and the id appended is then somebody else's live connection.
- `Broadcast` instead of `Signal`: correct, and it wakes every waiter to have all but one go back to sleep.
