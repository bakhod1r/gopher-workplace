# Two Transfers, Two Orders, One Deadlock

## Intuition

Deadlock is a property of the *set* of orders in the system, not of any one function. "Lock the source, then the destination" looks like a discipline and is actually direction-dependent: run it both ways at once and A→B waits on B while B→A waits on A. Sorting the two locks by a stable identity before taking them removes the cycle by construction — one of the two transfers simply waits its turn.

## Approach

1. Sort the pair by a stable key — here `Account.ID` — before locking.
2. Take `first` then `second`, and unlock in the reverse order via `defer`.
3. Do the balance check and the two updates with both locks held.
4. Direction is then a property of the arithmetic, not of the locking.

## Solution

```go
// Package ledgertransfer — Gopher Workplace challenge.
package ledgertransfer

import (
	"errors"
	"sync"
)

// ErrInsufficientFunds reports a transfer the source account cannot cover.
var ErrInsufficientFunds = errors.New("insufficient funds")

// Account is one ledger account. Accounts are locked individually so unrelated
// transfers proceed in parallel; the price of that is that any two-account
// operation must take its locks in an order every caller agrees on.
type Account struct {
	ID      int
	mu      sync.Mutex
	balance int64
}

// NewAccount opens an account with an opening balance.
func NewAccount(id int, opening int64) *Account {
	return &Account{ID: id, balance: opening}
}

// Balance reports the account balance.
func (a *Account) Balance() int64 {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.balance
}

// Transfer moves amount from one account to the other, holding both locks. The
// hook runs once the first lock is held — it is what the ledger's test harness
// uses to interleave two transfers deliberately.
//
// Examples:
//
//	Transfer(a, b, 50, nil)                  => nil, 50 moved
//	Transfer(a, b, 10_000, nil)              => ErrInsufficientFunds
//	Transfer(a, b, 1) and Transfer(b, a, 1)  => both complete, total preserved
func Transfer(from, to *Account, amount int64, hook func()) error {
	if from == to {
		return nil
	}

	first, second := from, to
	if first.ID > second.ID {
		first, second = second, first
	}

	first.mu.Lock()
	defer first.mu.Unlock()
	if hook != nil {
		hook()
	}
	second.mu.Lock()
	defer second.mu.Unlock()

	if from.balance < amount {
		return ErrInsufficientFunds
	}
	from.balance -= amount
	to.balance += amount
	return nil
}
```

## Walkthrough

- The interleaving test starts `Transfer(a, b)` and `Transfer(b, a)` and holds each at the hook, with its first lock taken.
- With source-first locking, one goroutine holds `a` and wants `b` while the other holds `b` and wants `a` — a cycle, and the bounded wait reports the deadlock instead of hanging the suite.
- Ordering by ID makes both transfers ask for account 1 first, so only one of them can be at the hook holding a lock; the other queues behind it, and both finish.
- The load test then runs 100,000 transfers in each direction and checks the total is preserved.

## Pitfalls

- The defect: the locks are taken in caller order, so opposite-direction transfers form a cycle. Fix: order the pair by `ID` before locking.
- Forgetting the `from == to` guard, which self-deadlocks on a non-reentrant mutex.
- Using pointer addresses as the order key — stable enough at runtime, but not reproducible or debuggable.
- "Fixing" it with a timeout and retry, which converts a deadlock into livelock under load.
