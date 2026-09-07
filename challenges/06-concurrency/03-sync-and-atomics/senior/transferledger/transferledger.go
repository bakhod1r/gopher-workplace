// Package transferledger — Gopher Workplace challenge.
package transferledger

import "sync"

// Account is one ledger account with its own lock, so unrelated transfers do
// not contend.
type Account struct {
	id      string
	mu      sync.Mutex
	balance int64
}

// NewAccount returns an account with an opening balance. IDs are unique.
func NewAccount(id string, balance int64) *Account {
	return &Account{id: id, balance: balance}
}

// ID returns the account identifier.
func (a *Account) ID() string { return a.id }

// Balance returns the current balance.
func (a *Account) Balance() int64 {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.balance
}

// Transfer moves amount from one account to another, holding both locks so no
// observer sees the money in neither place. It reports false when the source
// is short. The two accounts must be distinct.
//
// Examples:
//
//	Transfer(a, b, 50)   => true
//	Transfer(a, b, 1e9)  => false
func Transfer(from, to *Account, amount int64) bool {
	// CHANGE CODE BELOW THIS LINE
	from.mu.Lock()
	defer from.mu.Unlock()
	to.mu.Lock()
	defer to.mu.Unlock()
	// CHANGE CODE ABOVE THIS LINE
	if from.balance < amount {
		return false
	}
	from.balance -= amount
	to.balance += amount
	return true
}
