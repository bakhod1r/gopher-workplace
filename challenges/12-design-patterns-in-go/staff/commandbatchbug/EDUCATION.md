# The Batch That Isn't Atomic

## Intuition

The command pattern's whole appeal here is that a list of `Op` values *is* the
request. A transfer is not "a debit, and then, separately, a credit" — it is one
thing that happens to be spelled with four ops. The mutex has to be scoped to that
thing.

The buggy `Batch` scopes it to the step instead. It takes and releases the lock once
per op, which means the interval between op 1 and op 2 is a moment at which any other
goroutine may run: it acquires the lock legitimately, reads a ledger where money has
left one account and not yet arrived at the other, and reports a total that never
existed in any consistent state of the system.

Two things follow from the same defect:

- **No isolation.** Readers see intermediate states; other writers interleave their
  ops with yours.
- **No atomicity.** Ops are applied as they are validated, so a rejection on the last
  op leaves the first ones committed. There is nothing to roll back with, because the
  lock — and therefore the exclusive right to undo — was already released.

The thing to internalise is that `go test -race` passes on the buggy version. Every
map access is under the mutex; there is no data race. Race-freedom is about *memory*,
atomicity is about *invariants*, and the detector only knows the first. This is the
class of concurrency bug you have to reason about rather than instrument for.

## Approach

1. Take the lock **once**, for the whole batch, and `defer` the unlock.
2. Build the result in a scratch map rather than in `l.balances`, so nothing is
   visible until the batch is known to be legal.
3. Validate each op against the pending value when the account already appears in the
   scratch map, and against the live balance otherwise — that is how the batch reads
   its own writes.
4. On any overdraft, return the error. The scratch map is discarded and the ledger was
   never touched, so no rollback code exists to be wrong.
5. Otherwise `maps.Copy` the pending values in. That publication happens under the
   same lock that did the validation, so it is a single indivisible transition.

## Solution

```go
func (l *Ledger) Batch(ops ...Op) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	// Validate against the balances the batch itself is building.
	pending := make(map[string]int64, len(ops))
	for _, op := range ops {
		balance, ok := pending[op.Account]
		if !ok {
			balance = l.balances[op.Account]
		}
		if balance+op.Delta < 0 {
			return &InsufficientFundsError{Account: op.Account, Balance: balance, Delta: op.Delta}
		}
		pending[op.Account] = balance + op.Delta
	}

	// Only once every op is known to be legal does anything become visible.
	maps.Copy(l.balances, pending)
	return nil
}
```

The `ok` check matters: `pending[op.Account]` returns 0 for an account the batch has
not touched yet, which would validate every first debit against a balance of zero.

## Walkthrough

**All-or-nothing.** `a=100, b=50, c=0` with ops `a-40`, `c+40`, `b-90`. The fixed
version builds `pending = {a:60, c:40}`, then hits `b-90` against a live balance of
50, returns the error, and `l.balances` is untouched — the deferred unlock is the only
thing that runs. The buggy version has already written `a=60` and `c=40` before it
discovers the problem, and it has released the lock between each of those writes, so
another goroutine may have read and acted on the phantom 40 in `c`.

**Indivisibility.** The graded test runs a four-op ring: `-7` from `from`, `+7` to
`via`, `-7` from `via`, `+7` to `to`. Money is conserved by construction, so `Total`
is invariant. With one lock for the batch, a reader is either before the batch or
after it; the watcher never sees anything but 4,000,000. With a lock per op, there are
three windows per batch in which the total is short by 7, and the watcher catches
about 40,000 of them in under 90 ms across 24,000 batches. The counterexample is
printed (`3999993`), which is exactly one op's worth of missing money.

`TestOverdraftIsCumulativeWithinTheBatch` is the case the buggy code accidentally gets
right — applying as it goes means it does read its own writes — and it is the case a
naive fix breaks: validating every op against `l.balances` up front, then applying,
lets two debits of 60 both pass against a balance of 100.

## Pitfalls

- Locking per op. It is race-detector-clean, reads naturally, and is wrong.
- Believing `-race` proves concurrency correctness. It finds unsynchronised memory
  access, not violated invariants.
- Validating everything against the live balances first and then applying: correct
  atomically, wrong cumulatively — two debits that only fit one at a time both pass.
- Reading `pending[account]` without the `ok` check, so an untouched account
  validates against 0 instead of its real balance.
- Applying to `l.balances` and rolling back on error: it works only if nothing else
  can observe the ledger meanwhile, which is the property you were trying to
  establish, and any panic mid-batch leaves the rollback undone.
- Unlocking before publishing the pending map — validation and publication must be
  the same critical section, or another batch validated against the same balances in
  between.
- Using `sync.RWMutex` and taking the read lock in `Batch` because "most of it is
  reading": the batch writes, and concurrent batches would then corrupt the map.
- Making the ops themselves atomic (`atomic.Int64` balances) — per-field atomicity
  gives you exactly the per-op locking you are trying to get rid of.
- Holding the lock across anything slow or reentrant; the batch must be short, since
  every reader now waits for the whole of it.
