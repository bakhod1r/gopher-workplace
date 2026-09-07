# ID Allocator

## Intuition

Atomic operations compose badly by default. `Load` is atomic and `Store` is atomic, but the pair is not: between them, any number of goroutines can run. Thirty-two workers can all load `7`, all decide `7 < limit`, and all store `8` — thirty-two customers with order ID 7 and a counter that advanced by one.

The correct primitive is compare-and-swap: "store `n+1`, but only if the counter is *still* `n`". Because the counter can legitimately have moved on, the CAS lives in a retry loop — a failed swap is not an error, it is news that somebody else drew first, so re-read and try again.

A plain `Add(1)` would be atomic and race-free too, but it cannot honour the limit: it would hand out IDs past the end of the block and only discover it afterwards. The bound is what forces CAS.

## Approach

1. Loop.
2. Load the current value.
3. If it is at or past the limit, the block is exhausted — return `0, false`.
4. `CompareAndSwap(n, n+1)`: on success this caller owns `n`; on failure, loop and re-read.

## Solution

```go
func (a *Allocator) Next() (int64, bool) {
	for {
		n := a.next.Load()
		if n >= a.limit {
			return 0, false
		}
		if a.next.CompareAndSwap(n, n+1) {
			return n, true
		}
	}
}
```

## Walkthrough

- Every sequential case passes with the bug: with one goroutine the window between load and store is empty.
- `TestNoDuplicateIDs` runs 100 rounds of 32 workers drawing from a block of exactly 32. The buggy version produces duplicates within the first few rounds, and the test names the repeated ID.
- The `Issued()` assertion is the second witness: with duplicates, the counter advances fewer times than IDs were handed out.
- The fixed version also guarantees no worker is spuriously refused — the block is exactly large enough, and every CAS retry eventually succeeds because the counter only moves forward.

## Pitfalls

- Replacing CAS with a mutex: correct, but it puts a lock on the hottest path in the API for a one-instruction problem.
- Using `Add(1)` and checking the result afterwards: IDs past the limit are already issued by then, and rolling back is another race.
- Forgetting the loop and treating a failed CAS as "block exhausted", which refuses valid draws under contention.
- Trusting `-race` to find this. It cannot: every access is atomic; the defect is a logic race.
