package casledger

import (
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// waitLimit bounds every wait in this file: running out is reported as a
// failure, never left to hang.
const waitLimit = 3 * time.Second

func settle(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(waitLimit)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		runtime.Gosched()
	}
	t.Fatalf("timed out waiting for %s", what)
}

func TestDebitRespectsTheBalance(t *testing.T) {
	cases := []struct {
		name        string
		start       int64
		amount      int64
		wantOK      bool
		wantBalance int64
	}{
		{"covered", 10, 4, true, 6},
		{"exact", 4, 4, true, 0},
		{"short", 3, 4, false, 3},
		{"empty", 0, 1, false, 0},
		{"zero_debit", 5, 0, true, 5},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := NewWallet(tc.start)

			if got := w.Debit(tc.amount); got != tc.wantOK {
				t.Fatalf("Debit(%d) = %v, want %v", tc.amount, got, tc.wantOK)
			}
			if got := w.Balance(); got != tc.wantBalance {
				t.Fatalf("Balance() = %d, want %d", got, tc.wantBalance)
			}
		})
	}
}

// TestConcurrentDebitsNeverOverspend is the discriminator: far more spenders
// than credits, all racing. Exactly `start` debits of 1 may succeed, and the
// balance must never dip below zero.
func TestConcurrentDebitsNeverOverspend(t *testing.T) {
	const spenders, each = 64, 1_000
	const start = int64(20_000)

	base := runtime.NumGoroutine()

	w := NewWallet(start)

	var granted atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < spenders; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < each; j++ {
				if w.Debit(1) {
					granted.Add(1)
				}
				if b := w.Balance(); b < 0 {
					t.Errorf("Balance() = %d — the wallet went negative", b)
					return
				}
			}
		}()
	}
	wg.Wait()

	if got := granted.Load(); got != start {
		t.Fatalf("granted %d debits of 1 against %d credits — the check and the write "+
			"were not one step", got, start)
	}
	if got := w.Balance(); got != 0 {
		t.Fatalf("Balance() = %d, want 0", got)
	}

	settle(t, "the spenders to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}

// TestMixedAmountsConserveCredit checks the same invariant with varying debit
// sizes, where an overspend can hide behind an unlucky interleaving.
func TestMixedAmountsConserveCredit(t *testing.T) {
	const spenders, each = 32, 1_000
	const start = int64(50_000)

	w := NewWallet(start)

	var spent atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < spenders; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			amount := int64(1 + i%7)
			for j := 0; j < each; j++ {
				if w.Debit(amount) {
					spent.Add(amount)
				}
			}
		}()
	}
	wg.Wait()

	if got, want := spent.Load()+w.Balance(), start; got != want {
		t.Fatalf("spent + balance = %d, want %d — credit was created or destroyed",
			got, want)
	}
	if got := w.Balance(); got < 0 {
		t.Fatalf("Balance() = %d, want a non-negative balance", got)
	}
}
