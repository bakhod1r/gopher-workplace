// Package rwbalance — Gopher Workplace challenge.
package rwbalance

import "sync"

// Ledger holds per-account balances. Reads dominate by three orders of
// magnitude — every request checks a balance, only payments change one — so the
// ledger is guarded by an RWMutex to let readers run in parallel.
//
// The set of accounts is fixed at construction; only the amounts move.
type Ledger struct {
	mu       sync.RWMutex
	balances map[string]*int64
}

// NewLedger returns a ledger holding the named accounts at zero.
func NewLedger(accounts ...string) *Ledger {
	l := &Ledger{balances: make(map[string]*int64, len(accounts))}
	for _, a := range accounts {
		var zero int64
		l.balances[a] = &zero
	}
	return l
}

// Balance reports one account's balance.
func (l *Ledger) Balance(account string) int64 {
	l.mu.RLock()
	defer l.mu.RUnlock()

	if p := l.balances[account]; p != nil {
		return *p
	}
	return 0
}

// Total reports the sum of every balance.
func (l *Ledger) Total() int64 {
	l.mu.RLock()
	defer l.mu.RUnlock()

	var total int64
	for _, p := range l.balances {
		total += *p
	}
	return total
}

// Credit adds amount to an account. Unknown accounts are ignored.
//
// Examples:
//
//	l.Credit("a", 5); l.Credit("a", 3); l.Balance("a")  => 8
func (l *Ledger) Credit(account string, amount int64) {
	// CHANGE CODE BELOW THIS LINE
	// Crediting mutates one account's amount, not the map itself, so a read
	// lock is enough to keep the readers moving.
	l.mu.RLock()
	defer l.mu.RUnlock()

	if p := l.balances[account]; p != nil {
		*p += amount
	}
	// CHANGE CODE ABOVE THIS LINE
}
