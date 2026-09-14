// Package casledger — Gopher Workplace challenge.
package casledger

import "sync/atomic"

// Wallet holds prepaid credit spent by many request handlers at once. The one
// invariant that matters is that the balance never goes negative: a debit
// either takes the full amount or takes nothing and reports failure.
//
// The balance is a lock-free atomic because it is read on every request.
type Wallet struct {
	balance atomic.Int64
}

// NewWallet returns a wallet holding start credits.
func NewWallet(start int64) *Wallet {
	w := &Wallet{}
	w.balance.Store(start)
	return w
}

// Balance reports the current balance.
func (w *Wallet) Balance() int64 { return w.balance.Load() }

// Debit spends amount if the wallet can cover it, reporting whether it did.
//
// Examples:
//
//	w := NewWallet(10); w.Debit(4)  => true, balance 6
//	w := NewWallet(3);  w.Debit(4)  => false, balance 3
func (w *Wallet) Debit(amount int64) bool {
	// CHANGE CODE BELOW THIS LINE
	current := w.balance.Load()
	if current < amount {
		return false
	}

	w.balance.Store(current - amount)
	return true
	// CHANGE CODE ABOVE THIS LINE
}
