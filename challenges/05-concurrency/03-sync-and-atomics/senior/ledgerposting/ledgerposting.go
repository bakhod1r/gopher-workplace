// Package ledgerposting — Gopher Workplace challenge.
package ledgerposting

import (
	"errors"
	"sync"
)

// ErrZeroAmount rejects a posting that would move no money.
var ErrZeroAmount = errors.New("ledgerposting: zero amount")

// Entry is one double-entry ledger line.
type Entry struct {
	Account string
	Amount  int64
}

// Ledger is the append-only posting journal. Several billing workers post to
// it at once, so the journal and the running balance move under one mutex.
type Ledger struct {
	mu      sync.Mutex
	entries []Entry
	balance int64
}

// NewLedger returns an empty ledger.
func NewLedger() *Ledger {
	return &Ledger{}
}

// Post appends an entry and applies it to the running balance. A zero amount
// is rejected: it is always a bug upstream, never a legitimate posting.
//
// Examples:
//
//	l.Post(Entry{"cash", 500})  => <nil>
//	l.Post(Entry{"cash", 0})    => ErrZeroAmount
func (l *Ledger) Post(e Entry) error {
	// CHANGE CODE BELOW THIS LINE
	l.mu.Lock()
	defer l.mu.Unlock()
	if e.Amount == 0 {
		return ErrZeroAmount
	}
	l.entries = append(l.entries, e)
	l.balance += e.Amount
	l.mu.Unlock()
	return nil
	// CHANGE CODE ABOVE THIS LINE
}

// Balance returns the running balance.
func (l *Ledger) Balance() int64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.balance
}

// Len returns how many entries were posted.
func (l *Ledger) Len() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.entries)
}
