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

	// CHANGE CODE BELOW THIS LINE
	first, second := from, to
	// CHANGE CODE ABOVE THIS LINE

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
