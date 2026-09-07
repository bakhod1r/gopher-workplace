package inflightleak

import (
	"errors"
	"fmt"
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

var errProcessing = errors.New("payment declined")

func TestSequentialRequestsAreNotDuplicates(t *testing.T) {
	tr := NewTracker()

	for i := 0; i < 3; i++ {
		if err := tr.Do("r1", func() error { return nil }); err != nil {
			t.Fatalf("attempt %d: Do() = %v, want nil", i, err)
		}
	}
	if got := tr.InFlight(); got != 0 {
		t.Fatalf("InFlight() = %d after every request finished, want 0", got)
	}
}

func TestConcurrentDuplicateIsRejected(t *testing.T) {
	tr := NewTracker()

	inside := make(chan struct{})
	release := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		done <- tr.Do("r1", func() error {
			close(inside)
			<-release
			return nil
		})
	}()
	<-inside

	if err := tr.Do("r1", func() error { return nil }); !errors.Is(err, ErrDuplicate) {
		t.Fatalf("Do() = %v, want ErrDuplicate", err)
	}

	close(release)
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("the first request returned %v, want nil", err)
		}
	case <-time.After(waitLimit):
		t.Fatal("the first request never finished")
	}
}

// TestFailedRequestIsRetryable is the discriminator: a declined payment is
// finished, so the client's retry must be accepted.
func TestFailedRequestIsRetryable(t *testing.T) {
	tr := NewTracker()

	if err := tr.Do("r1", func() error { return errProcessing }); !errors.Is(err, errProcessing) {
		t.Fatalf("Do() = %v, want %v", err, errProcessing)
	}
	if got := tr.InFlight(); got != 0 {
		t.Fatalf("InFlight() = %d after a failed request, want 0 — the id is stuck in "+
			"the map forever", got)
	}

	if err := tr.Do("r1", func() error { return nil }); err != nil {
		t.Fatalf("the retry after a failure returned %v, want nil — the id can never be "+
			"used again", err)
	}
}

// TestPanickingRequestIsRetryable covers the other abnormal exit.
func TestPanickingRequestIsRetryable(t *testing.T) {
	tr := NewTracker()

	func() {
		defer func() { _ = recover() }()
		_ = tr.Do("r1", func() error { panic("processor blew up") })
	}()

	if got := tr.InFlight(); got != 0 {
		t.Fatalf("InFlight() = %d after a panicking request, want 0", got)
	}
}

// TestFailuresDoNotGrowTheMap is the resource ceiling.
func TestFailuresDoNotGrowTheMap(t *testing.T) {
	const requests = 100_000

	base := runtime.NumGoroutine()

	tr := NewTracker()
	for i := 0; i < requests; i++ {
		_ = tr.Do(fmt.Sprintf("r%d", i), func() error { return errProcessing })
	}

	if got := tr.InFlight(); got != 0 {
		t.Fatalf("the tracker is holding %d finished requests — this is the memory leak "+
			"that ends in an OOM kill", got)
	}

	settle(t, "nothing to be left running",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}

// TestConcurrentMixedOutcomes keeps the accounting exact under load.
func TestConcurrentMixedOutcomes(t *testing.T) {
	const requests = 5_000

	tr := NewTracker()

	var wg sync.WaitGroup
	var failures atomic.Int64
	for i := 0; i < requests; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := tr.Do(fmt.Sprintf("r%d", i), func() error {
				if i%2 == 0 {
					return errProcessing
				}
				return nil
			})
			if errors.Is(err, errProcessing) {
				failures.Add(1)
			}
		}()
	}
	wg.Wait()

	if got := failures.Load(); got != requests/2 {
		t.Fatalf("%d failures, want %d", got, requests/2)
	}
	if got := tr.InFlight(); got != 0 {
		t.Fatalf("InFlight() = %d after every request finished, want 0", got)
	}
}
