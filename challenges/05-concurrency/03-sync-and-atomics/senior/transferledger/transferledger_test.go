package transferledger

import (
	"sync"
	"testing"
	"time"
)

func TestTransfer(t *testing.T) {
	cases := []struct {
		name     string
		fromBal  int64
		toBal    int64
		amount   int64
		wantOK   bool
		wantFrom int64
		wantTo   int64
	}{
		{"simple_transfer", 100, 0, 40, true, 60, 40},
		{"exact_balance", 100, 5, 100, true, 0, 105},
		{"insufficient_funds", 30, 0, 40, false, 30, 0},
		{"zero_amount", 30, 10, 0, true, 30, 10},
		{"empty_source", 0, 10, 1, false, 0, 10},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a := NewAccount("acct-a", tc.fromBal)
			b := NewAccount("acct-b", tc.toBal)
			if got := Transfer(a, b, tc.amount); got != tc.wantOK {
				t.Fatalf("Transfer() = %v, want %v", got, tc.wantOK)
			}
			if got := a.Balance(); got != tc.wantFrom {
				t.Errorf("from balance = %d, want %d", got, tc.wantFrom)
			}
			if got := b.Balance(); got != tc.wantTo {
				t.Errorf("to balance = %d, want %d", got, tc.wantTo)
			}
		})
	}
}

// TestOppositeTransfersDoNotDeadlock is the regression test: money moves both
// ways between the same pair of accounts at the same time, which is ordinary
// traffic for a payments ledger.
func TestOppositeTransfersDoNotDeadlock(t *testing.T) {
	const rounds = 5000
	a := NewAccount("acct-a", 100000)
	b := NewAccount("acct-b", 100000)

	done := make(chan struct{})
	go func() {
		defer close(done)
		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			for i := 0; i < rounds; i++ {
				Transfer(a, b, 1)
			}
		}()
		go func() {
			defer wg.Done()
			for i := 0; i < rounds; i++ {
				Transfer(b, a, 1)
			}
		}()
		wg.Wait()
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("transfers deadlocked: two goroutines took the two account locks in opposite orders")
	}

	if got := a.Balance() + b.Balance(); got != 200000 {
		t.Errorf("total = %d, want 200000", got)
	}
}

// TestManyPairsStayConsistent runs a wider mesh of accounts in both directions.
func TestManyPairsStayConsistent(t *testing.T) {
	const (
		accounts = 6
		rounds   = 1000
	)
	accts := make([]*Account, accounts)
	for i := range accts {
		accts[i] = NewAccount(string(rune('a'+i)), 1000)
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		var wg sync.WaitGroup
		for i := 0; i < accounts; i++ {
			for j := 0; j < accounts; j++ {
				if i == j {
					continue
				}
				wg.Add(1)
				go func(i, j int) {
					defer wg.Done()
					for r := 0; r < rounds/accounts; r++ {
						Transfer(accts[i], accts[j], 1)
					}
				}(i, j)
			}
		}
		wg.Wait()
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("transfers deadlocked across the account mesh")
	}

	var total int64
	for _, a := range accts {
		total += a.Balance()
	}
	if want := int64(accounts * 1000); total != want {
		t.Errorf("total = %d, want %d", total, want)
	}
}
