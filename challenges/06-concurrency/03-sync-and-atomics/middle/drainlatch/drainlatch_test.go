package drainlatch

import (
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
)

type step string

const (
	enter step = "enter"
	exit  step = "exit"
)

func TestLatchEnterExit(t *testing.T) {
	cases := []struct {
		name          string
		steps         []step
		wantInflight  int
		wantPeak      int
		wantAdmitted  int64
		wantCompleted int64
	}{
		{"fresh", nil, 0, 0, 0, 0},
		{"one_in", []step{enter}, 1, 1, 1, 0},
		{"one_in_one_out", []step{enter, exit}, 0, 1, 1, 1},
		{"three_concurrent", []step{enter, enter, enter}, 3, 3, 3, 0},
		{"peak_then_drop", []step{enter, enter, exit, enter}, 2, 2, 3, 1},
		{"exit_without_enter", []step{exit}, 0, 0, 0, 0},
		{"extra_exits_ignored", []step{enter, exit, exit, exit}, 0, 1, 1, 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			l := NewLatch()
			for _, s := range tc.steps {
				if s == enter {
					if !l.Enter() {
						t.Fatal("Enter() = false on an open latch, want true")
					}
				} else {
					l.Exit()
				}
			}
			if got := l.Inflight(); got != tc.wantInflight {
				t.Errorf("Inflight() = %d, want %d", got, tc.wantInflight)
			}
			if got := l.Peak(); got != tc.wantPeak {
				t.Errorf("Peak() = %d, want %d", got, tc.wantPeak)
			}
			if got := l.Admitted(); got != tc.wantAdmitted {
				t.Errorf("Admitted() = %d, want %d", got, tc.wantAdmitted)
			}
			if got := l.Completed(); got != tc.wantCompleted {
				t.Errorf("Completed() = %d, want %d", got, tc.wantCompleted)
			}
			if l.Draining() {
				t.Error("Draining() = true before any Drain call")
			}
		})
	}
}

func TestLatchDrainOnIdleLatch(t *testing.T) {
	l := NewLatch()
	if got := l.Drain(); got != 0 {
		t.Errorf("Drain() on idle latch = %d, want 0", got)
	}
	if !l.Draining() {
		t.Error("Draining() = false after Drain, want true")
	}
	if l.Enter() {
		t.Error("Enter() after Drain = true, want false")
	}
	if got := l.Refused(); got != 1 {
		t.Errorf("Refused() = %d, want 1", got)
	}
	// A second Drain must return immediately, not block.
	if got := l.Drain(); got != 0 {
		t.Errorf("second Drain() = %d, want 0", got)
	}
}

// TestLatchDrainWaitsForInflight parks a request inside the latch, starts the
// drain, and only then lets the request finish. Drain must not return early.
func TestLatchDrainWaitsForInflight(t *testing.T) {
	l := NewLatch()
	if !l.Enter() {
		t.Fatal("Enter() = false, want true")
	}

	drained := make(chan int64, 1)
	go func() { drained <- l.Drain() }()

	// Spin until the drain has flipped the flag, without sleeping.
	for spins := 0; !l.Draining(); spins++ {
		if spins > 50_000_000 {
			t.Fatal("Drain() never set the draining flag")
		}
		runtime.Gosched()
	}

	if l.Enter() {
		t.Error("Enter() during drain = true, want false")
	}
	select {
	case n := <-drained:
		t.Fatalf("Drain() returned %d while a request was still in flight", n)
	default:
	}

	l.Exit()
	if got := <-drained; got != 1 {
		t.Errorf("Drain() = %d, want 1", got)
	}
	if got := l.Inflight(); got != 0 {
		t.Errorf("Inflight() = %d, want 0", got)
	}
}

// TestLatchGracefulShutdown is the real scenario: many handlers running while
// shutdown begins. Every admitted request must complete, and no request may be
// admitted after the drain returns.
func TestLatchGracefulShutdown(t *testing.T) {
	const workers, perWorker = 40, 30
	l := NewLatch()

	var admitted, refused atomic.Int64
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func() {
			defer wg.Done()
			<-start
			for i := 0; i < perWorker; i++ {
				if l.Enter() {
					admitted.Add(1)
					l.Exit()
				} else {
					refused.Add(1)
				}
			}
		}()
	}

	close(start)
	total := l.Drain()
	wg.Wait()

	if got := l.Inflight(); got != 0 {
		t.Errorf("Inflight() after Drain = %d, want 0", got)
	}
	if got := l.Admitted(); got != admitted.Load() {
		t.Errorf("Admitted() = %d, but workers counted %d admissions", got, admitted.Load())
	}
	if got := l.Completed(); got != l.Admitted() {
		t.Errorf("Completed() = %d, want it to equal Admitted() = %d", got, l.Admitted())
	}
	if total > l.Completed() {
		t.Errorf("Drain() returned %d, more than Completed() = %d", total, l.Completed())
	}
	if got, want := admitted.Load()+refused.Load(), int64(workers*perWorker); got != want {
		t.Errorf("admitted + refused = %d, want %d", got, want)
	}
	if got := l.Refused(); got != refused.Load() {
		t.Errorf("Refused() = %d, but workers counted %d refusals", got, refused.Load())
	}
	if !l.Draining() {
		t.Error("Draining() = false after shutdown")
	}
	// Nothing may get in once the drain has completed.
	if l.Enter() {
		t.Error("Enter() after shutdown = true, want false")
	}
}

// TestLatchNoWorkLost checks the accounting under a burst that starts before
// the drain and finishes after it.
func TestLatchNoWorkLost(t *testing.T) {
	const workers = 32
	l := NewLatch()

	release := make(chan struct{})
	var entered atomic.Int64
	var wg sync.WaitGroup
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func() {
			defer wg.Done()
			if l.Enter() {
				entered.Add(1)
				<-release
				l.Exit()
			}
		}()
	}

	// Let every goroutine make its Enter decision before releasing them.
	for spins := 0; l.Inflight() < workers; spins++ {
		if spins > 50_000_000 {
			t.Fatalf("only %d of %d goroutines entered", l.Inflight(), workers)
		}
		runtime.Gosched()
	}

	done := make(chan int64, 1)
	go func() { done <- l.Drain() }()
	close(release)
	wg.Wait()

	if got := <-done; got != int64(workers) {
		t.Errorf("Drain() = %d, want %d", got, workers)
	}
	if got := entered.Load(); got != int64(workers) {
		t.Errorf("%d goroutines entered, want %d", got, workers)
	}
	if got := l.Peak(); got != workers {
		t.Errorf("Peak() = %d, want %d", got, workers)
	}
}
