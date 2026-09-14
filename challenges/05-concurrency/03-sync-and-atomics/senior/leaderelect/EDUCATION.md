# Leader Election

## Intuition

`Load` is atomic. `Store` is atomic. `Load` *then* `Store` is not — it is two atomic operations with an arbitrarily long window between them, and thirty-two goroutines can all execute the `Load` inside that window. They all see `false`, they all store `true`, and they all return "you are the leader".

`CompareAndSwap` exists precisely to close that window: compare and store happen as one indivisible operation, and the return value tells you whether you were the one who made the change. That boolean *is* the election result.

Note what the race detector says about the buggy version: nothing. Every access goes through the atomic API, so there is no data race — just a broken invariant. Race-free and correct are different properties.

## Approach

1. Express the claim as a conditional transition: `false → true`.
2. `e.held.CompareAndSwap(false, true)` performs it and reports whether this caller won.
3. Losers return false immediately; the winner records the term.

## Solution

```go
func (e *Election) Acquire(node string) bool {
	if !e.held.CompareAndSwap(false, true) {
		return false
	}
	e.winners.Add(1)
	e.leader.Store(node)
	return true
}
```

## Walkthrough

- Every sequential case passes with the bug: with one goroutine, the window between `Load` and `Store` has nobody in it.
- `TestOnlyOneLeaderPerTerm` runs 200 terms of 32 replicas released from one starting gate. The buggy version elects several leaders within the first handful of terms and the test names the term and the count.
- `Winners()` is a second, independent witness: it counts how many callers were *told* they won, so a "fix" that returns false while still claiming the lease is caught too.
- `TestReleaseOpensNextTerm` pins the other direction — the fix must not make the lease permanently unclaimable.

## Pitfalls

- Guarding the check-then-act with a mutex: correct, but it puts a lock on the hottest path when one CAS instruction does the job.
- `Swap(true)` and inspecting the old value — actually equivalent here, and fine; `CompareAndSwap` states the intent more plainly.
- Retrying the CAS in a loop: wrong for an election. A failed CAS means somebody else is the leader, which is an answer, not a reason to try again.
- Assuming `-race` would have caught this. It cannot: the bug is a logic race between atomic operations, not a data race.
