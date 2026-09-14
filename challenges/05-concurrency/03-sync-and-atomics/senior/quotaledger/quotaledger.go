// Package quotaledger — Gopher Workplace challenge.
package quotaledger

import "sync"

// Ledger tracks how much of its monthly quota each tenant has spent. The API
// gateway calls Reserve on every request, and a rejection is ordinary traffic:
// a tenant at its ceiling is refused thousands of times an hour.
type Ledger struct {
	mu    sync.Mutex
	used  map[string]int
	limit int
}

// NewLedger returns a ledger with a per-tenant limit.
func NewLedger(limit int) *Ledger {
	return &Ledger{used: map[string]int{}, limit: limit}
}

// Reserve books n units against a tenant's quota. It reports false, and books
// nothing, when the reservation would exceed the limit.
//
// Examples:
//
//	l := NewLedger(100); l.Reserve("acme", 30)   => true
//	l := NewLedger(10);  l.Reserve("acme", 30)   => false
func (l *Ledger) Reserve(tenant string, n int) bool {
	// CHANGE CODE BELOW THIS LINE
	l.mu.Lock()
	if l.used[tenant]+n > l.limit {
		return false
	}
	l.used[tenant] += n
	l.mu.Unlock()
	return true
	// CHANGE CODE ABOVE THIS LINE
}

// Used reports how much of the quota a tenant has spent.
func (l *Ledger) Used(tenant string) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.used[tenant]
}

// Release gives units back to a tenant's quota.
func (l *Ledger) Release(tenant string, n int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.used[tenant] -= n
	if l.used[tenant] < 0 {
		l.used[tenant] = 0
	}
}
