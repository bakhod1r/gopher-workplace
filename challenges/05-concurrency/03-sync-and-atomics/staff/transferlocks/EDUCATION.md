# Ledger Transfer Locking

## Intuition

Deadlock is a cycle: A holds x and wants y, B holds y and wants x. You cannot remove the holding or the wanting, so you remove the cycle — by making every goroutine acquire locks in the same global order. Any total order works as long as everyone agrees; the account ID is already unique and immutable, so it is the natural one.

## Approach

1. Note that the acquisition order is `from` then `to` — i.e. it depends on the caller's arguments.
2. Two opposing transfers therefore acquire in opposite orders.
3. Sort the two accounts by ID before locking, so both transfers take the lower ID first.

## Solution

```go
	// CHANGE CODE BELOW THIS LINE
	first, second := from, to
	if first.ID > second.ID {
		first, second = second, first
	}
	// CHANGE CODE ABOVE THIS LINE

	first.mu.Lock()
```

## Walkthrough

Goroutine 1 transfers A→B, goroutine 2 transfers B→A. In the buggy version goroutine 1 holds A and wants B, while goroutine 2 holds B and wants A: neither can proceed, and both accounts are frozen for the life of the process. With the ordering fix, both goroutines take account 1's lock first, so the second one simply waits at the first acquisition — no cycle, no deadlock — and the pressure test's 100_000 bidirectional transfers drain with the total conserved. The critical section is unchanged: both mutexes are still held for the whole transfer, so no reader sees the money in neither account.

## Pitfalls

- `TryLock` with a retry loop: it avoids deadlock and introduces livelock plus unbounded latency under contention.
- Ordering by pointer address: it works and is unstable across runs, which makes incidents unreproducible; an immutable ID is better.
- Forgetting the `from == to` early return, so the same mutex is locked twice — an instant self-deadlock.
- One global ledger mutex: correct, and it serialises every transfer in the system.
