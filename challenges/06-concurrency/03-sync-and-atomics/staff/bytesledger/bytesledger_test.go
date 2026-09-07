package bytesledger

import (
	"runtime"
	"sync"
	"testing"
)

func TestLedger(t *testing.T) {
	cases := []struct {
		name         string
		adds         []int64
		wantTotal    int64
		wantRequests int64
	}{
		{"zero_value", nil, 0, 0},
		{"single_response", []int64{100}, 100, 1},
		{"two_responses", []int64{100, 50}, 150, 2},
		{"zero_length_response", []int64{0, 10}, 10, 2},
		{"large_responses", []int64{1 << 40, 1 << 40}, 1 << 41, 2},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var l Ledger
			for _, n := range tc.adds {
				l.Add(n)
			}
			if got := l.Total(); got != tc.wantTotal {
				t.Errorf("Total() = %d, want %d", got, tc.wantTotal)
			}
			if got := l.Requests(); got != tc.wantRequests {
				t.Errorf("Requests() = %d, want %d", got, tc.wantRequests)
			}
		})
	}
}

// TestConcurrentAddsAreNotLost is the pressure test: 100_000 responses across
// every core. The request count already uses an atomic, so any gap between
// Requests() and Total()/8 is bytes the customer was not billed for.
func TestConcurrentAddsAreNotLost(t *testing.T) {
	const responses = 100_000

	workers := runtime.GOMAXPROCS(0)
	if workers < 2 {
		workers = 2
	}
	perWorker := responses / workers

	var l Ledger
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func() {
			defer wg.Done()
			<-start
			for i := 0; i < perWorker; i++ {
				l.Add(8)
			}
		}()
	}
	close(start)
	wg.Wait()

	wantRequests := int64(workers * perWorker)
	if got := l.Requests(); got != wantRequests {
		t.Fatalf("Requests() = %d, want %d", got, wantRequests)
	}
	if got, want := l.Total(), wantRequests*8; got != want {
		t.Fatalf("Total() = %d, want %d — %d bytes were lost", got, want, want-got)
	}
}

func TestBillingJobCanReadWhileServing(t *testing.T) {
	var l Ledger
	stop := make(chan struct{})
	done := make(chan struct{})

	go func() {
		defer close(done)
		for {
			select {
			case <-stop:
				return
			default:
			}
			if total := l.Total(); total < 0 {
				t.Errorf("Total() = %d, want a non-negative tally", total)
				return
			}
		}
	}()

	for i := 0; i < 50_000; i++ {
		l.Add(4)
	}
	close(stop)
	<-done

	if got := l.Total(); got != 200_000 {
		t.Errorf("Total() = %d, want 200000", got)
	}
}

func TestAddIsAllocationFree(t *testing.T) {
	var l Ledger
	if allocs := testing.AllocsPerRun(1000, func() { l.Add(1) }); allocs != 0 {
		t.Errorf("Add allocates %.1f times per run, want 0", allocs)
	}
}
