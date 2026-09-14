package ledgertransfer

import (
	"errors"
	"sync"
	"testing"
	"time"
)

const (
	transferCount = 100_000
	opening       = 1_000_000
)

func TestTransfer(t *testing.T) {
	cases := []struct {
		name     string
		amount   int64
		wantErr  error
		wantFrom int64
		wantTo   int64
	}{
		{"moves_funds", 50, nil, opening - 50, opening + 50},
		{"exact_balance", opening, nil, 0, 2 * opening},
		{"insufficient_funds", opening + 1, ErrInsufficientFunds, opening, opening},
		{"zero_amount", 0, nil, opening, opening},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a, b := NewAccount(1, opening), NewAccount(2, opening)
			err := Transfer(a, b, tc.amount, nil)

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Transfer() = %v, want %v", err, tc.wantErr)
			}
			if a.Balance() != tc.wantFrom || b.Balance() != tc.wantTo {
				t.Errorf("balances = %d, %d; want %d, %d", a.Balance(), b.Balance(), tc.wantFrom, tc.wantTo)
			}
		})
	}
}

// TestTransferOppositeDirections forces the interleaving that a production
// ledger hits by accident: two transfers between the same pair, in opposite
// directions, each holding its first lock before either asks for its second.
func TestTransferOppositeDirections(t *testing.T) {
	a, b := NewAccount(1, opening), NewAccount(2, opening)

	var arrived sync.WaitGroup
	arrived.Add(2)
	both := make(chan struct{})
	go func() {
		arrived.Wait()
		close(both)
	}()

	// hook is called with the first lock held. It waits, bounded, for the other
	// transfer to reach the same point; the bound is what keeps a correct
	// implementation — which cannot have both transfers here at once — moving.
	hook := func() {
		arrived.Done()
		select {
		case <-both:
		case <-time.After(200 * time.Millisecond):
		}
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		var wg sync.WaitGroup
		wg.Add(2)
		go func() { defer wg.Done(); _ = Transfer(a, b, 1, hook) }()
		go func() { defer wg.Done(); _ = Transfer(b, a, 1, hook) }()
		wg.Wait()
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("two transfers between the same pair deadlocked — each holds the lock the other is waiting for")
	}

	if total := a.Balance() + b.Balance(); total != 2*opening {
		t.Errorf("total ledger balance = %d, want %d", total, 2*opening)
	}
}

// TestTransferUnderLoad runs the same pair in both directions at volume; the
// ledger must stay balanced and the run must finish.
func TestTransferUnderLoad(t *testing.T) {
	a, b := NewAccount(1, opening), NewAccount(2, opening)

	done := make(chan struct{})
	go func() {
		defer close(done)
		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			for i := 0; i < transferCount; i++ {
				_ = Transfer(a, b, 1, nil)
			}
		}()
		go func() {
			defer wg.Done()
			for i := 0; i < transferCount; i++ {
				_ = Transfer(b, a, 1, nil)
			}
		}()
		wg.Wait()
	}()

	select {
	case <-done:
	case <-time.After(20 * time.Second):
		t.Fatal("ledger deadlocked under load")
	}

	if total := a.Balance() + b.Balance(); total != 2*opening {
		t.Errorf("total ledger balance = %d, want %d", total, 2*opening)
	}
}
