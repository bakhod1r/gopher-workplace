// Package balancegate — Gopher Workplace challenge.
package balancegate

import (
	"sync"
	"sync/atomic"
)

// Treasury releases payouts only when the float can cover them. Payout workers
// park until enough money has settled; every settlement broadcasts, because
// the operators cannot know which waiting payout a deposit unblocks.
type Treasury struct {
	mu      sync.Mutex
	cond    *sync.Cond
	balance int64
	frozen  bool
	waiting atomic.Int64
}

// NewTreasury returns a treasury with an opening balance.
func NewTreasury(opening int64) *Treasury {
	t := &Treasury{balance: opening}
	t.cond = sync.NewCond(&t.mu)
	return t
}

// Payout blocks until the treasury is unfrozen and holds at least amount, then
// pays it out and returns the remaining balance. The balance never goes
// negative: a payout is released only against money that is actually there.
//
// Examples:
//
//	NewTreasury(100).Payout(40)  => 60
//	NewTreasury(40).Payout(40)   => 0
func (t *Treasury) Payout(amount int64) int64 {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.waiting.Add(1)
	// CHANGE CODE BELOW THIS LINE
	if t.frozen || t.balance < amount {
		t.cond.Wait()
	}
	// CHANGE CODE ABOVE THIS LINE
	t.waiting.Add(-1)
	t.balance -= amount
	return t.balance
}

// Settle adds money to the float and wakes the waiting payouts.
func (t *Treasury) Settle(amount int64) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.balance += amount
	t.cond.Broadcast()
}

// Freeze halts payouts for a compliance review.
func (t *Treasury) Freeze() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.frozen = true
	t.cond.Broadcast()
}

// Unfreeze lifts the compliance hold. It broadcasts because the freeze flag
// changed; whether a payout can proceed still depends on the balance.
func (t *Treasury) Unfreeze() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.frozen = false
	t.cond.Broadcast()
}

// Balance returns the current float.
func (t *Treasury) Balance() int64 {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.balance
}

// Waiting reports how many payouts are parked.
func (t *Treasury) Waiting() int64 { return t.waiting.Load() }
