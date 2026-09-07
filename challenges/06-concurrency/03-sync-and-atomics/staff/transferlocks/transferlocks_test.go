package transferlocks

import (
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestTransfer(t *testing.T) {
	cases := []struct {
		name     string
		fromOpen int64
		toOpen   int64
		amount   int64
		wantOK   bool
		wantFrom int64
		wantTo   int64
	}{
		{"simple_transfer", 100, 0, 30, true, 70, 30},
		{"exact_balance", 50, 0, 50, true, 0, 50},
		{"insufficient_funds", 10, 0, 50, false, 10, 0},
		{"zero_amount", 10, 5, 0, true, 10, 5},
		{"large_amount", 1 << 40, 0, 1 << 39, true, 1 << 39, 1 << 39},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var l Ledger
			from := NewAccount(1, tc.fromOpen)
			to := NewAccount(2, tc.toOpen)

			if got := l.Transfer(from, to, tc.amount); got != tc.wantOK {
				t.Fatalf("Transfer = %v, want %v", got, tc.wantOK)
			}
			if got := from.Balance(); got != tc.wantFrom {
				t.Errorf("from balance = %d, want %d", got, tc.wantFrom)
			}
			if got := to.Balance(); got != tc.wantTo {
				t.Errorf("to balance = %d, want %d", got, tc.wantTo)
			}
		})
	}
}

func TestSelfTransferIsANoOp(t *testing.T) {
	var l Ledger
	a := NewAccount(1, 100)

	if got := l.Transfer(a, a, 40); !got {
		t.Fatal("Transfer to self = false, want true")
	}
	if got := a.Balance(); got != 100 {
		t.Errorf("balance = %d, want 100", got)
	}
}

// TestOpposingTransfersDoNotDeadlock pins the interleaving that a
// caller-ordered lock acquisition cannot survive: one goroutine transfers
// A -> B while another transfers B -> A, each having taken its first lock.
func TestOpposingTransfersDoNotDeadlock(t *testing.T) {
	a := NewAccount(1, 1_000)
	b := NewAccount(2, 1_000)

	arrived := make(chan struct{}, 2)
	proceed := make(chan struct{})

	l := &Ledger{
		afterFirstLock: func() {
			arrived <- struct{}{}
			select {
			case <-proceed:
			case <-time.After(300 * time.Millisecond):
			}
		},
	}

	done := make(chan struct{}, 2)
	go func() { l.Transfer(a, b, 100); done <- struct{}{} }()
	go func() { l.Transfer(b, a, 100); done <- struct{}{} }()

	// Let both goroutines reach their second acquisition as closely together
	// as the lock ordering allows.
	select {
	case <-arrived:
	case <-time.After(3 * time.Second):
		t.Fatal("no transfer ever took its first lock")
	}
	select {
	case <-arrived:
	case <-time.After(time.Second):
	}
	close(proceed)

	for i := 0; i < 2; i++ {
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Fatal("a transfer never completed: two transfers took the account locks in opposite orders and deadlocked")
		}
	}

	if total := a.Balance() + b.Balance(); total != 2_000 {
		t.Errorf("total = %d, want 2000", total)
	}
}

// TestConcurrentTransfersConserveMoney is the pressure test: 100_000 transfers
// in both directions across every core, with the total conserved.
func TestConcurrentTransfersConserveMoney(t *testing.T) {
	const transfers = 100_000

	workers := runtime.GOMAXPROCS(0)
	if workers < 2 {
		workers = 2
	}
	perWorker := transfers / workers

	accounts := []*Account{
		NewAccount(1, 1_000_000),
		NewAccount(2, 1_000_000),
		NewAccount(3, 1_000_000),
		NewAccount(4, 1_000_000),
	}

	var l Ledger
	start := make(chan struct{})
	finished := make(chan struct{})

	var wg sync.WaitGroup
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func(w int) {
			defer wg.Done()
			<-start
			for i := 0; i < perWorker; i++ {
				from := accounts[(w+i)%len(accounts)]
				to := accounts[(w+i+1)%len(accounts)]
				if i%2 == 0 {
					from, to = to, from
				}
				l.Transfer(from, to, 1)
			}
		}(w)
	}

	go func() {
		wg.Wait()
		close(finished)
	}()

	close(start)
	select {
	case <-finished:
	case <-time.After(20 * time.Second):
		t.Fatal("the transfer load never drained: the ledger deadlocked under contention")
	}

	var total int64
	for _, a := range accounts {
		total += a.Balance()
	}
	if want := int64(4_000_000); total != want {
		t.Fatalf("total = %d, want %d", total, want)
	}
}
