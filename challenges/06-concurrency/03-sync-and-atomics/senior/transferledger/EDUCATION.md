# Transfer Ledger

## Intuition

A deadlock needs four conditions, and the one you can actually design away is *circular wait*. `Transfer(a, b, …)` takes `a` then `b`; `Transfer(b, a, …)` takes `b` then `a`. Run them together and each holds what the other needs. Neither ever gives up, and the two accounts are frozen for the lifetime of the process.

The fix is not to lock less or to add timeouts; it is to make a cycle impossible by imposing a **global order** on the locks. If every goroutine in the system always acquires the lower-ordered lock first, there is no arrangement of goroutines that forms a cycle. Any total order will do, as long as everybody uses the same one.

## Approach

1. Choose a stable, unique key per lock — the account ID is exactly that.
2. Sort the two accounts by that key into `first` and `second`.
3. Lock `first`, then `second`, deferring both unlocks.
4. Do the balance arithmetic in terms of `from`/`to`, which is unaffected by the locking order.

## Solution

```go
func Transfer(from, to *Account, amount int64) bool {
	first, second := from, to
	if first.id > second.id {
		first, second = second, first
	}
	first.mu.Lock()
	defer first.mu.Unlock()
	second.mu.Lock()
	defer second.mu.Unlock()

	if from.balance < amount {
		return false
	}
	from.balance -= amount
	to.balance += amount
	return true
}
```

## Walkthrough

- Every sequential case passes with the bug in place; one goroutine can never deadlock against itself.
- `TestOppositeTransfersDoNotDeadlock` runs 5000 transfers each way. The buggy version wedges within the first few iterations; the test's five-second bound turns that into a named failure rather than a hung suite.
- `TestManyPairsStayConsistent` runs a 6×6 mesh, where the buggy ordering has 30 chances per round to form a cycle.
- Both tests also assert conservation of money, which catches a "fix" that drops one of the locks to dodge the deadlock.

## Pitfalls

- Ordering by `from`/`to` rather than by a stable key — that is the bug, restated.
- Ordering by a mutable field (balance, name-at-the-time): the order can change between two calls and the cycle returns.
- `TryLock` with a back-off retry loop: it avoids the deadlock but introduces livelock and a lot of wasted work; ordering is simpler and total.
- Locking only the source account "because the destination only grows": a concurrent reader then sees the money in neither account.
- Calling `Transfer(a, a, …)`: with any single-lock-per-account scheme this self-deadlocks, which is why the contract requires distinct accounts.
