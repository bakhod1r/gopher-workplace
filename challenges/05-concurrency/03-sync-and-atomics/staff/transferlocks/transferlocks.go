// Package transferlocks — Gopher Workplace challenge.
package transferlocks

import "sync"

// Account is one ledger account. ID is immutable and unique.
type Account struct {
	ID      int
	mu      sync.Mutex
	balance int64
}

// NewAccount returns an account with an opening balance.
func NewAccount(id int, opening int64) *Account {
	return &Account{ID: id, balance: opening}
}

// Balance returns the current balance.
func (a *Account) Balance() int64 {
	a.mu.Lock()
	defer a.mu.Unlock()

	return a.balance
}

// Ledger moves money between accounts. Both accounts must be held for the
// duration of a transfer so no reader can observe money in neither place.
type Ledger struct {
	// afterFirstLock, when set, runs once the first of the two account locks
	// has been taken. Tests use it to pin the interleaving; production leaves
	// it nil.
	afterFirstLock func()
}

// Transfer moves amount from one account to another. It returns false when the
// source cannot cover the amount.
//
// Examples:
//
//	Transfer(a(100), b(0), 30)  => true; a=70 b=30
//	Transfer(a(10), b(0), 50)   => false; balances unchanged
func (l *Ledger) Transfer(from, to *Account, amount int64) bool {
	if from == to {
		return true
	}

	// CHANGE CODE BELOW THIS LINE
	first, second := from, to
	// CHANGE CODE ABOVE THIS LINE

	first.mu.Lock()
	if l.afterFirstLock != nil {
		l.afterFirstLock()
	}
	second.mu.Lock()

	defer second.mu.Unlock()
	defer first.mu.Unlock()

	if from.balance < amount {
		return false
	}
	from.balance -= amount
	to.balance += amount

	return true
}
