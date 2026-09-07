package admissionlimit

import (
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestAcquire(t *testing.T) {
	cases := []struct {
		name    string
		limit   int64
		acquire int
		release int
		wantOK  bool
	}{
		{"first_slot", 2, 1, 0, true},
		{"second_slot", 2, 2, 0, true},
		{"over_the_cap", 2, 3, 0, false},
		{"slot_freed", 1, 2, 1, true},
		{"limit_zero_means_one", 0, 1, 0, true},
		{"limit_zero_rejects_second", 0, 2, 0, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			l := NewLimiter(tc.limit)

			var got bool
			for i := 0; i < tc.acquire; i++ {
				if i == tc.acquire-1 {
					for r := 0; r < tc.release; r++ {
						l.Release()
					}
				}
				got = l.Acquire()
			}
			if got != tc.wantOK {
				t.Errorf("final Acquire() = %v, want %v", got, tc.wantOK)
			}
		})
	}
}

// TestTwoArrivalsCannotBothPassTheCap pins the interleaving a check-then-act
// limiter cannot survive: both callers read the in-flight count, then both act
// on it. Exactly one may be admitted.
func TestTwoArrivalsCannotBothPassTheCap(t *testing.T) {
	l := NewLimiter(1)

	var arrivals int32
	arrived := make(chan struct{}, 2)
	gate := make(chan struct{})

	l.afterLoad = func() {
		if atomic.AddInt32(&arrivals, 1) <= 2 {
			arrived <- struct{}{}
			<-gate
		}
	}

	results := make(chan bool, 2)
	for i := 0; i < 2; i++ {
		go func() { results <- l.Acquire() }()
	}

	for i := 0; i < 2; i++ {
		select {
		case <-arrived:
		case <-time.After(3 * time.Second):
			t.Fatal("both callers never reached the cap check")
		}
	}
	close(gate)

	admitted := 0
	for i := 0; i < 2; i++ {
		select {
		case ok := <-results:
			if ok {
				admitted++
			}
		case <-time.After(3 * time.Second):
			t.Fatal("an Acquire never returned")
		}
	}

	if admitted != 1 {
		t.Fatalf("%d callers were admitted with a cap of 1: the count was read and acted on as two separate steps", admitted)
	}
	if got := l.InFlight(); got != 1 {
		t.Errorf("InFlight() = %d, want 1", got)
	}
}

// TestPeakConcurrencyStaysAtTheCap is the pressure test: 100_000 acquire
// attempts across every core, with the peak observed concurrency tracked
// atomically. It must never exceed the configured limit.
func TestPeakConcurrencyStaysAtTheCap(t *testing.T) {
	const (
		attempts = 100_000
		limit    = 4
	)

	workers := runtime.GOMAXPROCS(0)
	if workers < 2 {
		workers = 2
	}
	perWorker := attempts / workers

	l := NewLimiter(limit)

	var live, peak int64
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func() {
			defer wg.Done()
			<-start
			for i := 0; i < perWorker; i++ {
				if !l.Acquire() {
					continue
				}
				n := atomic.AddInt64(&live, 1)
				for {
					old := atomic.LoadInt64(&peak)
					if n <= old || atomic.CompareAndSwapInt64(&peak, old, n) {
						break
					}
				}
				atomic.AddInt64(&live, -1)
				l.Release()
			}
		}()
	}
	close(start)
	wg.Wait()

	if peak > limit {
		t.Fatalf("peak concurrency = %d, want at most %d", peak, limit)
	}
	if got := l.InFlight(); got != 0 {
		t.Fatalf("InFlight() = %d after every release, want 0", got)
	}
}

func TestAcquireIsAllocationFree(t *testing.T) {
	l := NewLimiter(1000)
	if allocs := testing.AllocsPerRun(1000, func() {
		if l.Acquire() {
			l.Release()
		}
	}); allocs != 0 {
		t.Errorf("Acquire/Release allocate %.1f times per run, want 0", allocs)
	}
}
