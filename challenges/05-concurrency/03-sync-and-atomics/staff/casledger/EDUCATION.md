# CAS Ledger

## Intuition

Atomic operations are indivisible *individually*. `Load` then `Store` is two of them with a decision in between, and any number of goroutines can be inside that gap at once. Each one reads a balance of 1, each concludes it can afford the debit, and each writes back what it computed from a value that is already stale. Credit is not just overspent — it is *created*: the test measuring `spent + balance` finds nearly three times what the wallet started with, because a stale `Store` overwrites debits that happened in between.

`CompareAndSwap` is the primitive that closes the gap. It writes only if the value is still exactly what was read, so a decision taken on stale state simply fails to commit. On failure you re-read and decide again — the loop is not a retry of the *write*, it is a retry of the *decision*, which is why the affordability check has to be inside it.

Note also what the race detector says: nothing. Every access is a properly typed atomic. This is a logic defect on top of race-free code, and only an invariant test finds it.

## Approach

1. Loop.
2. Load the current balance and decide whether it covers the amount; if not, return false.
3. `CompareAndSwap(current, current-amount)`; on success return true, on failure loop and re-decide.

## Solution

```go
for {
	current := w.balance.Load()
	if current < amount {
		return false
	}
	if w.balance.CompareAndSwap(current, current-amount) {
		return true
	}
}
```

## Walkthrough

- Every sequential case passes with the bug: with one goroutine there is no gap to lose.
- `TestConcurrentDebitsNeverOverspend` pins the number exactly — 64_000 attempts against 20_000 credits must grant exactly 20_000 — so both overspending and over-refusing fail.
- The in-loop `Balance() < 0` check catches the invariant breaking *while* the test runs, not only at the end.
- `TestMixedAmountsConserveCredit` uses seven different debit sizes and asserts conservation (`spent + balance == start`), which is the property a real ledger reconciles against.
- `go test -race` passes on the buggy code, which is the lesson: the detector proves the absence of data races, not the presence of correctness.

## Pitfalls

- Load–decide–Store on shared atomic state — the defect here.
- `Add(-amount)` followed by a negative check and an `Add(amount)` rollback: other goroutines can observe the negative balance in between.
- Putting the affordability check outside the CAS loop: the retry then commits a decision made against a balance that no longer exists.
- Assuming `-race` covers this: it reports unsynchronised access, and every access here is synchronised.
