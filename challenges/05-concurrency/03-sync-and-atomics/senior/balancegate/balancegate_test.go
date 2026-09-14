package balancegate

import (
	"runtime"
	"testing"
	"time"
)

func TestPayoutWithFunds(t *testing.T) {
	cases := []struct {
		name    string
		opening int64
		payouts []int64
		want    []int64
	}{
		{"single_payout", 100, []int64{40}, []int64{60}},
		{"exact_balance", 40, []int64{40}, []int64{0}},
		{"two_payouts", 100, []int64{40, 30}, []int64{60, 30}},
		{"zero_payout", 10, []int64{0}, []int64{10}},
		{"drain_in_steps", 9, []int64{3, 3, 3}, []int64{6, 3, 0}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tr := NewTreasury(tc.opening)
			for i, amount := range tc.payouts {
				if got := tr.Payout(amount); got != tc.want[i] {
					t.Fatalf("Payout(%d) #%d = %d, want %d", amount, i, got, tc.want[i])
				}
			}
		})
	}
}

// TestPartialSettlementDoesNotRelease is the regression test: a settlement
// broadcasts, but a payout woken by money that is still not enough must go
// back to sleep rather than overdraw the float.
func TestPartialSettlementDoesNotRelease(t *testing.T) {
	tr := NewTreasury(0)
	done := make(chan int64, 1)
	go func() { done <- tr.Payout(100) }()

	deadline := time.Now().Add(3 * time.Second)
	for tr.Waiting() != 1 && time.Now().Before(deadline) {
		runtime.Gosched()
	}
	if tr.Waiting() != 1 {
		t.Fatal("timed out waiting for the payout to park")
	}

	tr.Settle(10)
	tr.Settle(20)

	// 30 does not cover a payout of 100: the worker must still be parked and
	// the float must be intact.
	window := time.Now().Add(300 * time.Millisecond)
	for time.Now().Before(window) {
		if b := tr.Balance(); b < 0 {
			t.Fatalf("Balance() = %d: a payout was released against money that was not there", b)
		}
		if w := tr.Waiting(); w != 1 {
			t.Fatalf("Waiting() = %d, want 1: the payout was released early", w)
		}
		runtime.Gosched()
	}

	tr.Settle(70)
	select {
	case left := <-done:
		if left != 0 {
			t.Fatalf("Payout(100) = %d, want 0", left)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("payout was never released after the float was covered")
	}
	if got := tr.Balance(); got != 0 {
		t.Errorf("Balance() = %d, want 0", got)
	}
}

// TestFreezeHoldsPayouts covers the other half of the predicate: money is
// available but the treasury is frozen.
func TestFreezeHoldsPayouts(t *testing.T) {
	tr := NewTreasury(100)
	tr.Freeze()

	done := make(chan int64, 1)
	go func() { done <- tr.Payout(40) }()

	deadline := time.Now().Add(3 * time.Second)
	for tr.Waiting() != 1 && time.Now().Before(deadline) {
		runtime.Gosched()
	}
	if tr.Waiting() != 1 {
		t.Fatal("timed out waiting for the payout to park while frozen")
	}
	if got := tr.Balance(); got != 100 {
		t.Fatalf("Balance() = %d while frozen, want 100 — a payout got through", got)
	}

	tr.Unfreeze()
	select {
	case left := <-done:
		if left != 60 {
			t.Fatalf("Payout(40) = %d, want 60", left)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("payout was never released after Unfreeze")
	}
}
