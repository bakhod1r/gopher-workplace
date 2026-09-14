// Package commandbatchbug — Gopher Workplace challenge.
package commandbatchbug

import (
	"fmt"
	"maps"
	"sync"
)

// Op is one step of a batch: it moves Delta into Account. A negative Delta is a
// debit.
type Op struct {
	Account string
	Delta   int64
}

// InsufficientFundsError reports a batch that would drive an account negative.
// The batch it names had no effect at all.
type InsufficientFundsError struct {
	Account string
	Balance int64
	Delta   int64
}

func (e *InsufficientFundsError) Error() string {
	return fmt.Sprintf("account %q: balance %d cannot absorb %d", e.Account, e.Balance, e.Delta)
}

// Ledger holds account balances. It is safe for concurrent use.
type Ledger struct {
	mu       sync.Mutex
	balances map[string]int64
}

// NewLedger returns a ledger seeded with the given balances.
func NewLedger(seed map[string]int64) *Ledger {
	b := make(map[string]int64, len(seed))
	maps.Copy(b, seed)
	return &Ledger{balances: b}
}

// Balance reports one account's balance.
func (l *Ledger) Balance(account string) int64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.balances[account]
}

// Total reports the sum of every balance.
//
// A transfer batch debits one account and credits another, so the total is
// invariant across it. Any observer that sees the total change has caught a batch
// half-applied.
func (l *Ledger) Total() int64 {
	l.mu.Lock()
	defer l.mu.Unlock()

	var sum int64
	for _, v := range l.balances {
		sum += v
	}
	return sum
}

// Snapshot returns a copy of every balance, consistent as of a single moment.
func (l *Ledger) Snapshot() map[string]int64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	return maps.Clone(l.balances)
}

// Batch applies every op as one indivisible unit.
//
// Two guarantees, both required:
//
//   - All or nothing. If any op would drive an account negative, Batch returns an
//     *InsufficientFundsError and the ledger is exactly as it was. Overdraft is
//     judged on the balances the batch itself is building, so two debits of 60
//     against a balance of 100 fail even though either alone would pass.
//   - Indivisible. No concurrent Balance, Total or Snapshot may observe a state
//     between the first op and the last. A transfer is either not yet applied or
//     fully applied — never half.
//
// An empty batch succeeds and changes nothing.
//
// Examples:
//
//	l := NewLedger(map[string]int64{"a": 100, "b": 0})
//	l.Batch(Op{"a", -30}, Op{"b", 30})   // nil; a=70, b=30
//	l.Batch(Op{"a", -90}, Op{"b", 90})   // *InsufficientFundsError; a=70, b=30
func (l *Ledger) Batch(ops ...Op) error {
	// CHANGE CODE BELOW THIS LINE
	for _, op := range ops {
		l.mu.Lock()
		balance := l.balances[op.Account]
		if balance+op.Delta < 0 {
			l.mu.Unlock()
			return &InsufficientFundsError{Account: op.Account, Balance: balance, Delta: op.Delta}
		}
		l.balances[op.Account] = balance + op.Delta
		l.mu.Unlock()
	}
	return nil
	// CHANGE CODE ABOVE THIS LINE
}
