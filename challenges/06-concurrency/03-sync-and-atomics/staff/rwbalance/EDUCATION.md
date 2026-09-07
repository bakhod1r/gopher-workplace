# RW Balance

## Intuition

`RLock` is not "a cheaper lock". It is a promise, made by the caller, that this critical section only *reads*. The mutex enforces nothing about that promise — it simply lets every `RLock` holder run at the same time.

The planted comment reasons that because `Credit` mutates an amount rather than the map, a read lock is enough. That is the wrong axis: what matters is not which object is written but that something is. `*p += amount` is load, add, store, and with 32 payers inside that sequence simultaneously, updates are lost — around 7% of them in the test run, which is precisely the kind of number that shows up as an unexplained reconciliation gap.

`Lock` is what makes the update atomic with respect to both other writers and every reader, so `Total` never sums a half-applied payment.

## Approach

1. Take the write lock in `Credit`.
2. Release it with `defer`.
3. Leave `Balance` and `Total` on `RLock` — they genuinely only read.

## Solution

```go
l.mu.Lock()
defer l.mu.Unlock()

if p := l.balances[account]; p != nil {
	*p += amount
}
```

## Walkthrough

- The sequential test passes with the bug: one goroutine at a time inside a read lock is indistinguishable from a write lock.
- `TestConcurrentCreditsLoseNothing` is the discriminator — the exact expected sum makes the loss impossible to miss, and the failure message reports how much money vanished.
- `TestReadersStayConsistentWhileWriting` keeps the read-heavy workload running throughout, which is what makes the `RWMutex` worth having in the first place: the fix must not turn every read into an exclusive section.
- `go test -race` reports the write/write race on the `int64` directly; the plain test catches it through arithmetic, so the puzzle fails either way.

## Pitfalls

- Using `RLock` for a read-modify-write — the defect here, and it is invisible until there is contention.
- Making the balance an `atomic.Int64` and keeping `RLock`: that fixes the lost updates but lets `Total` observe a mixture of pre- and post-payment values across accounts.
- Upgrading `RLock` to `Lock` inside the same critical section: Go's `RWMutex` has no upgrade, and attempting one deadlocks.
- Locking around the map lookup but releasing before the increment: the pointer outlives the lock, so the write is unguarded again.
