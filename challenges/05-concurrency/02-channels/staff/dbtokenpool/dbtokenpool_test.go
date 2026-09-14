package dbtokenpool

import (
	"errors"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

var errQuery = errors.New("query failed")

func waitGoroutines(t *testing.T, limit int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if runtime.NumGoroutine() <= limit {
			return
		}
		runtime.Gosched()
	}
	t.Fatalf("%d goroutines still running, want <= %d: callers are blocked waiting for connections that were never returned", runtime.NumGoroutine(), limit)
}

// withinDeadline runs one With call and fails if the pool has run dry.
func withinDeadline(t *testing.T, p *Pool, f func(Conn) error, what string) error {
	t.Helper()
	res := make(chan error, 1)
	go func() { res <- p.With(f) }()
	select {
	case err := <-res:
		return err
	case <-time.After(5 * time.Second):
		t.Fatalf("%s: With blocked — the pool has %d of %d connections left", what, p.Available(), p.Size())
		return nil
	}
}

func TestWithReturnsTheConnection(t *testing.T) {
	cases := []struct {
		name   string
		size   int
		errs   []error
		wantOK bool
	}{
		{"single_success", 2, []error{nil}, true},
		{"single_failure", 2, []error{errQuery}, false},
		{"failure_then_success", 2, []error{errQuery, nil}, true},
		{"more_failures_than_connections", 2, []error{errQuery, errQuery, errQuery}, false},
		{"size_one_repeated_failures", 1, []error{errQuery, errQuery, errQuery, errQuery}, false},
		{"size_clamped", 0, []error{errQuery, nil}, true},
		{"all_success", 4, []error{nil, nil, nil, nil, nil}, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			base := runtime.NumGoroutine()
			p := NewPool(tc.size)
			if got := p.Available(); got != p.Size() {
				t.Fatalf("Available() = %d, want %d", got, p.Size())
			}

			var last error
			for i, want := range tc.errs {
				got := withinDeadline(t, p, func(Conn) error { return want }, "call "+string(rune('0'+i)))
				if !errors.Is(got, want) {
					t.Errorf("call %d: err = %v, want %v", i, got, want)
				}
				last = got
			}
			if (last == nil) != tc.wantOK {
				t.Errorf("last err = %v, wantOK = %v", last, tc.wantOK)
			}
			if got := p.Available(); got != p.Size() {
				t.Errorf("Available() = %d, want %d — connections were not returned", got, p.Size())
			}
			waitGoroutines(t, base+2)
		})
	}
}

// TestPoolSurvivesAnOutage is the scenario: every query fails for a while, and
// the pool must be intact when the database comes back.
func TestPoolSurvivesAnOutage(t *testing.T) {
	const size, failures = 4, 500
	base := runtime.NumGoroutine()
	p := NewPool(size)

	for i := 0; i < failures; i++ {
		err := withinDeadline(t, p, func(Conn) error { return errQuery }, "outage query")
		if !errors.Is(err, errQuery) {
			t.Fatalf("query %d: err = %v, want errQuery", i, err)
		}
	}
	if got := p.Available(); got != size {
		t.Errorf("Available() after the outage = %d, want %d", got, size)
	}
	// The database recovers.
	if err := withinDeadline(t, p, func(Conn) error { return nil }, "recovery query"); err != nil {
		t.Errorf("recovery query err = %v, want nil", err)
	}
	waitGoroutines(t, base+2)
}

// TestPanicStillReturnsTheConnection checks the cleanup survives a panicking
// query, which is what a driver bug looks like from here.
func TestPanicStillReturnsTheConnection(t *testing.T) {
	base := runtime.NumGoroutine()
	p := NewPool(2)

	func() {
		defer func() { _ = recover() }()
		_ = p.With(func(Conn) error { panic("driver blew up") })
	}()

	if got := p.Available(); got != p.Size() {
		t.Errorf("Available() = %d, want %d — a panicking query lost its connection", got, p.Size())
	}
	if err := withinDeadline(t, p, func(Conn) error { return nil }, "after panic"); err != nil {
		t.Errorf("err = %v, want nil", err)
	}
	waitGoroutines(t, base+2)
}

// TestConcurrentBorrowersUnderErrors is the load test: many callers, most of
// them failing, over a small pool.
func TestConcurrentBorrowersUnderErrors(t *testing.T) {
	const size, workers, perWorker = 4, 32, 200
	base := runtime.NumGoroutine()
	p := NewPool(size)

	var inUse atomic.Int64
	var peak atomic.Int64
	var done atomic.Int64

	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func(w int) {
			defer wg.Done()
			<-start
			for i := 0; i < perWorker; i++ {
				_ = p.With(func(Conn) error {
					n := inUse.Add(1)
					for {
						pk := peak.Load()
						if n <= pk || peak.CompareAndSwap(pk, n) {
							break
						}
					}
					runtime.Gosched()
					inUse.Add(-1)
					done.Add(1)
					if i%3 == 0 {
						return errQuery
					}
					return nil
				})
			}
		}(w)
	}
	close(start)

	finished := make(chan struct{})
	go func() { wg.Wait(); close(finished) }()
	select {
	case <-finished:
	case <-time.After(15 * time.Second):
		t.Fatalf("borrowers deadlocked: %d of %d queries ran, pool has %d of %d connections left",
			done.Load(), workers*perWorker, p.Available(), p.Size())
	}

	if got, want := done.Load(), int64(workers*perWorker); got != want {
		t.Errorf("%d queries ran, want %d", got, want)
	}
	if got := peak.Load(); got > int64(size) {
		t.Errorf("peak concurrent connections = %d, want <= %d", got, size)
	}
	if got := p.Available(); got != size {
		t.Errorf("Available() = %d, want %d", got, size)
	}
	waitGoroutines(t, base+2)
}
