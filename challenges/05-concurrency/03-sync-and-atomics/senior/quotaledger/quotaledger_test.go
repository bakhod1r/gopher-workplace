package quotaledger

import (
	"runtime"
	"sync"
	"testing"
	"time"
)

// await spins until cond holds, failing the test instead of hanging forever.
func await(t *testing.T, cond func() bool, what string) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		runtime.Gosched()
	}
	t.Fatalf("timed out waiting for %s", what)
}

func TestReserve(t *testing.T) {
	cases := []struct {
		name     string
		limit    int
		reserves []int
		wantOK   []bool
		wantUsed int
	}{
		{"within_limit", 100, []int{30}, []bool{true}, 30},
		{"exactly_at_limit", 100, []int{100}, []bool{true}, 100},
		{"over_limit_rejected", 10, []int{30}, []bool{false}, 0},
		{"accumulates", 100, []int{40, 40}, []bool{true, true}, 80},
		{"second_call_rejected", 50, []int{40, 20}, []bool{true, false}, 40},
		{"zero_units", 0, []int{0}, []bool{true}, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			l := NewLedger(tc.limit)
			for i, n := range tc.reserves {
				done := make(chan bool, 1)
				go func() { done <- l.Reserve("acme", n) }()
				select {
				case got := <-done:
					if got != tc.wantOK[i] {
						t.Fatalf("Reserve(acme, %d) #%d = %v, want %v", n, i, got, tc.wantOK[i])
					}
				case <-time.After(3 * time.Second):
					t.Fatalf("Reserve(acme, %d) #%d deadlocked", n, i)
				}
			}
			usedCh := make(chan int, 1)
			go func() { usedCh <- l.Used("acme") }()
			select {
			case got := <-usedCh:
				if got != tc.wantUsed {
					t.Errorf("Used(acme) = %d, want %d", got, tc.wantUsed)
				}
			case <-time.After(3 * time.Second):
				t.Fatal("Used deadlocked: an earlier Reserve did not release the mutex")
			}
		})
	}
}

// TestLedgerUsableAfterRejection is the regression test: a tenant at its
// ceiling is refused constantly, and every refusal must leave the ledger
// usable for every other tenant.
func TestLedgerUsableAfterRejection(t *testing.T) {
	l := NewLedger(10)
	if l.Reserve("acme", 50) {
		t.Fatal("Reserve over the limit = true, want false")
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		l.Reserve("globex", 5)
		l.Release("globex", 5)
	}()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("ledger deadlocked after a rejected reservation")
	}

	if got := l.Used("globex"); got != 0 {
		t.Errorf("Used(globex) = %d, want 0", got)
	}
}

// TestConcurrentTenants mixes accepted and rejected reservations.
func TestConcurrentTenants(t *testing.T) {
	const workers = 32
	l := NewLedger(workers / 2)

	var accepted, rejected int32
	var mu sync.Mutex
	start := make(chan struct{})
	finished := make(chan struct{}, workers)
	for i := 0; i < workers; i++ {
		go func() {
			<-start
			ok := l.Reserve("acme", 1)
			mu.Lock()
			if ok {
				accepted++
			} else {
				rejected++
			}
			mu.Unlock()
			finished <- struct{}{}
		}()
	}
	close(start)

	got := 0
	await(t, func() bool {
		for {
			select {
			case <-finished:
				got++
			default:
				return got == workers
			}
		}
	}, "all reservations to finish")

	mu.Lock()
	defer mu.Unlock()
	if int(accepted) != workers/2 {
		t.Errorf("accepted = %d, want %d", accepted, workers/2)
	}
	if int(rejected) != workers/2 {
		t.Errorf("rejected = %d, want %d", rejected, workers/2)
	}
	if got := l.Used("acme"); got != workers/2 {
		t.Errorf("Used(acme) = %d, want %d", got, workers/2)
	}
}
