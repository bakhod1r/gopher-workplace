package commandbatchbug

import (
	"errors"
	"maps"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestBatchAppliesEveryOp(t *testing.T) {
	l := NewLedger(map[string]int64{"a": 100, "b": 0})
	if err := l.Batch(Op{"a", -30}, Op{"b", 30}); err != nil {
		t.Fatalf("Batch() error = %v, want nil", err)
	}
	want := map[string]int64{"a": 70, "b": 30}
	if got := l.Snapshot(); !maps.Equal(got, want) {
		t.Errorf("balances = %v, want %v", got, want)
	}
}

func TestEmptyBatch(t *testing.T) {
	l := NewLedger(map[string]int64{"a": 5})
	if err := l.Batch(); err != nil {
		t.Fatalf("Batch() error = %v, want nil", err)
	}
	if got := l.Balance("a"); got != 5 {
		t.Errorf("a = %d, want 5", got)
	}
}

func TestBatchCanCreateAccounts(t *testing.T) {
	l := NewLedger(nil)
	if err := l.Batch(Op{"new", 10}); err != nil {
		t.Fatalf("Batch() error = %v, want nil", err)
	}
	if got := l.Balance("new"); got != 10 {
		t.Errorf("new = %d, want 10", got)
	}
}

func TestOverdraftIsRejected(t *testing.T) {
	l := NewLedger(map[string]int64{"a": 10})
	err := l.Batch(Op{"a", -11})

	var ife *InsufficientFundsError
	if !errors.As(err, &ife) {
		t.Fatalf("Batch() error = %v, want *InsufficientFundsError", err)
	}
	if ife.Account != "a" {
		t.Errorf("error names account %q, want %q", ife.Account, "a")
	}
	if got := l.Balance("a"); got != 10 {
		t.Errorf("a = %d, want 10", got)
	}
}

func TestOverdraftIsCumulativeWithinTheBatch(t *testing.T) {
	l := NewLedger(map[string]int64{"a": 100, "b": 0})
	err := l.Batch(Op{"a", -60}, Op{"b", 60}, Op{"a", -60}, Op{"b", 60})

	var ife *InsufficientFundsError
	if !errors.As(err, &ife) {
		t.Fatalf("Batch() error = %v, want *InsufficientFundsError (two debits of 60 do not both fit in 100)", err)
	}
	want := map[string]int64{"a": 100, "b": 0}
	if got := l.Snapshot(); !maps.Equal(got, want) {
		t.Errorf("balances = %v, want %v", got, want)
	}
}

// TestFailedBatchLeavesNoTrace is the all-or-nothing half of the contract: a batch
// that fails on its last op must not leave its earlier ops applied.
func TestFailedBatchLeavesNoTrace(t *testing.T) {
	l := NewLedger(map[string]int64{"a": 100, "b": 50, "c": 0})
	before := l.Snapshot()

	err := l.Batch(
		Op{"a", -40}, // fine
		Op{"c", 40},  // fine
		Op{"b", -90}, // overdraws b — the whole batch must be abandoned
	)
	var ife *InsufficientFundsError
	if !errors.As(err, &ife) {
		t.Fatalf("Batch() error = %v, want *InsufficientFundsError", err)
	}

	after := l.Snapshot()
	if !maps.Equal(after, before) {
		t.Errorf("balances = %v, want %v: a rejected batch must have no effect, but the ops before the failure were left applied",
			after, before)
	}
}

func TestSequentialBatchesCompose(t *testing.T) {
	l := NewLedger(map[string]int64{"a": 100, "b": 0})
	for range 5 {
		if err := l.Batch(Op{"a", -10}, Op{"b", 10}); err != nil {
			t.Fatalf("Batch() error = %v, want nil", err)
		}
	}
	want := map[string]int64{"a": 50, "b": 50}
	if got := l.Snapshot(); !maps.Equal(got, want) {
		t.Errorf("balances = %v, want %v", got, want)
	}
}

// TestBatchIsIndivisibleUnderConcurrency is the graded test — the difficulty dial.
//
// Every batch is a transfer ring that conserves money, so the total is invariant.
// A watcher reads Total in a tight loop while writers hammer the ledger; if it ever
// sees a different total, it has observed a batch part-way applied. The whole run
// must also finish inside a wall-clock deadline, so "fix" it by serialising
// everything behind a sleep and the test still fails.
func TestBatchIsIndivisibleUnderConcurrency(t *testing.T) {
	const (
		accounts = 4
		writers  = 6
		rounds   = 4000
		deadline = 20 * time.Second
	)

	seed := map[string]int64{}
	names := []string{"a", "b", "c", "d"}
	for _, n := range names {
		seed[n] = 1_000_000
	}
	l := NewLedger(seed)
	want := int64(accounts) * 1_000_000

	var bad atomic.Int64
	var sawTotal atomic.Int64
	stop := make(chan struct{})
	done := make(chan struct{})

	// The watcher: the total can never legitimately change.
	go func() {
		defer close(done)
		for {
			select {
			case <-stop:
				return
			default:
			}
			if got := l.Total(); got != want {
				bad.Add(1)
				sawTotal.Store(got)
			}
		}
	}()

	var wg sync.WaitGroup
	for w := range writers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for r := range rounds {
				from := names[(w+r)%accounts]
				via := names[(w+r+1)%accounts]
				to := names[(w+r+2)%accounts]
				// A four-op ring: money leaves from, hops through via, lands on to.
				if err := l.Batch(
					Op{from, -7},
					Op{via, 7},
					Op{via, -7},
					Op{to, 7},
				); err != nil {
					t.Errorf("Batch() error = %v, want nil", err)
					return
				}
			}
		}()
	}

	finished := make(chan struct{})
	go func() {
		wg.Wait()
		close(finished)
	}()

	select {
	case <-finished:
	case <-time.After(deadline):
		close(stop)
		<-done
		t.Fatalf("%d writers x %d batches did not finish within %v", writers, rounds, deadline)
	}

	close(stop)
	<-done

	if n := bad.Load(); n != 0 {
		t.Errorf("a concurrent reader saw the ledger total change %d times (e.g. %d, want %d): every batch conserves money, so a total that moves means a reader observed a batch half-applied — the batch is not indivisible",
			n, sawTotal.Load(), want)
	}
	if got := l.Total(); got != want {
		t.Errorf("final total = %d, want %d", got, want)
	}
}

// TestConcurrentBatchesAndRejections mixes batches that must fail into the load:
// a rejected batch must leave nothing behind, even under contention.
func TestConcurrentBatchesAndRejections(t *testing.T) {
	l := NewLedger(map[string]int64{"a": 1000, "b": 1000, "poor": 0})
	want := int64(2000)

	var wg sync.WaitGroup
	for w := range 6 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 2000 {
				if w%2 == 0 {
					_ = l.Batch(Op{"a", -1}, Op{"b", 1})
					_ = l.Batch(Op{"b", -1}, Op{"a", 1})
				} else {
					// Always rejected: "poor" cannot go negative.
					if err := l.Batch(Op{"a", -5}, Op{"poor", -1}); err == nil {
						t.Error("Batch() = nil, want *InsufficientFundsError")
						return
					}
				}
			}
		}()
	}
	wg.Wait()

	if got := l.Total(); got != want {
		t.Errorf("total = %d, want %d (rejected batches must not have moved money)", got, want)
	}
	if got := l.Balance("poor"); got != 0 {
		t.Errorf("poor = %d, want 0", got)
	}
}
