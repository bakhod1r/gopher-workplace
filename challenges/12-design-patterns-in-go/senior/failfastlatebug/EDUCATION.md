# Rejected, After the Fact

## The bug

`Transfer` debits and writes the audit line *first*, then validates:

```go
l.debit(from, amount)
l.record(fmt.Sprintf("debit %s %d", from, amount))

if _, ok := l.balances[from]; !ok { return ErrNoSuchAccount }
…
```

Every early return after those two lines leaves the money gone and the audit line
written. The error is correct and useless: the caller is told the transfer failed
while the ledger says half of it happened.

There is a second, sharper consequence. `l.debit(from, amount)` is
`l.balances[from] -= amount`, and a map write **creates** the key. So by the time
the code asks whether `from` exists, it does — the check can no longer fail, and
an unknown source is reported as `ErrInsufficientFunds` while an account that was
never opened now sits in the ledger with a negative balance.

## Why it looks correct

Every individual piece is right. The checks are complete, the sentinels are
well-named, the happy path debits, credits, records and notifies in a sensible
order. Reviewers read the checks, agree with them, and move on — the diff that
introduced this probably *added* a check, at the top of the block where the other
checks already were, without noticing the block was no longer first.

Unit tests that only assert the returned error all pass. It takes a test that
inspects the ledger *after* a rejection to see anything, and "check the state
after a failure" is exactly the assertion people leave out.

The insufficient-funds check is also written to look deliberate:
`if l.balances[from] < 0` reads as "did that debit take us negative?" — a test
that only makes sense *because* the debit already happened. The bug is
self-reinforcing.

## The fix

Validate first; touch nothing until every check has passed:

```go
func (l *Ledger) Transfer(from, to string, amount int) error {
	if _, ok := l.balances[from]; !ok {
		return ErrNoSuchAccount
	}
	if _, ok := l.balances[to]; !ok {
		return ErrNoSuchAccount
	}
	if from == to {
		return ErrSameAccount
	}
	if amount <= 0 {
		return ErrBadAmount
	}
	if l.balances[from] < amount {
		return ErrInsufficientFunds
	}

	l.debit(from, amount)
	l.record(fmt.Sprintf("debit %s %d", from, amount))
	l.credit(to, amount)
	l.record(fmt.Sprintf("credit %s %d", to, amount))
	l.notify(to, fmt.Sprintf("you received %d", amount))
	return nil
}
```

Note the funds check changes shape with the move: with the debit no longer
applied, the question is `balances[from] < amount` rather than `balances[from] < 0`.
`<` and not `<=`, so transferring the entire balance is allowed.

## Walkthrough

`TestUnknownSourceDoesNotCreateAnAccount` isolates the map-write effect: with the
bug, `Balance("nobody")` is `-30` after a transfer that was reported as failed.
Nothing in the code ever intended to open an account; a compound assignment on a
map did it.

`TestNoMoneyIsCreatedOrDestroyed` is the invariant worth stealing for real
ledgers. It runs four transfers — three rejected, one accepted — and only checks
that the total is unchanged. It says nothing about error values and catches every
variant of this bug, including ones a future refactor might reintroduce.

`TestAuditRecordsOnlyWhatHappened` covers the half that has no owner. A refund can
restore a balance; nothing can retract a line from an append-only log, which is
why the log entry must not be written until the operation is certain.

## Pitfalls

- Undoing the debit on each failure path (`l.credit(from, amount)` before every
  `return`): five chances to forget one, and the audit line is still there.
- Moving the checks up but keeping `if l.balances[from] < 0`, which is now always
  false — every transfer is affordable, and balances go negative.
- Writing `<=` in the funds check, which quietly forbids emptying an account.
- Checking existence with `l.balances[from] != 0` instead of comma-ok: an account
  with a zero balance is a real account.
- Recording the audit line before the credit "so the order reads well" — if the
  credit could fail, the log again describes something that did not happen.
- Testing only the returned error. The bug is entirely in the state left behind.
