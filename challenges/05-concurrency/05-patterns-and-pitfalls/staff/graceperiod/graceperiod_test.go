package graceperiod

import (
	"errors"
	"runtime"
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

// shutdownWithin runs Shutdown under a hard bound and returns its error.
func shutdownWithin(t *testing.T, s *Server, grace time.Duration) error {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- s.Shutdown(grace) }()
	select {
	case err := <-done:
		return err
	case <-time.After(waitLimit):
		t.Fatal("Shutdown never returned — the orchestrator SIGKILLs the process and " +
			"every in-flight request is dropped, not just the stuck one")
		return nil
	}
}

func TestShutdownDrainsHandlers(t *testing.T) {
	const handlers = 200

	s := NewServer()
	var finished atomic.Int64
	for i := 0; i < handlers; i++ {
		s.Handle(func(stop <-chan struct{}) {
			<-stop
			finished.Add(1)
		})
	}

	if err := shutdownWithin(t, s, time.Second); err != nil {
		t.Fatalf("Shutdown() = %v, want nil", err)
	}
	if got := finished.Load(); got != handlers {
		t.Fatalf("%d of %d handlers finished before Shutdown returned", got, handlers)
	}
}

// TestStuckHandlerEndsTheGracePeriod is the discriminator: one handler will
// never finish, and the process still has to leave on time.
func TestStuckHandlerEndsTheGracePeriod(t *testing.T) {
	base := runtime.NumGoroutine()

	s := NewServer()
	release := make(chan struct{})
	s.Handle(func(stop <-chan struct{}) { <-release })

	var finished atomic.Int64
	for i := 0; i < 10; i++ {
		s.Handle(func(stop <-chan struct{}) {
			<-stop
			finished.Add(1)
		})
	}

	start := time.Now()
	err := shutdownWithin(t, s, 50*time.Millisecond)

	if !errors.Is(err, ErrDrainTimeout) {
		t.Fatalf("Shutdown() = %v, want ErrDrainTimeout", err)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("Shutdown took %v against a 50ms grace period", elapsed)
	}
	if got := finished.Load(); got != 10 {
		t.Fatalf("%d of 10 healthy handlers finished, want 10", got)
	}

	close(release)
	settle(t, "the handlers to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}

// TestShutdownReturnsAsSoonAsDrained keeps the grace period an upper bound, not
// a sleep.
func TestShutdownReturnsAsSoonAsDrained(t *testing.T) {
	s := NewServer()
	s.Handle(func(stop <-chan struct{}) { <-stop })

	start := time.Now()
	if err := shutdownWithin(t, s, 2*time.Second); err != nil {
		t.Fatalf("Shutdown() = %v, want nil", err)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("Shutdown took %v although every handler had finished — the grace "+
			"period is a limit, not a wait", elapsed)
	}
}

// TestShutdownIsIdempotent covers the second call.
func TestShutdownIsIdempotent(t *testing.T) {
	s := NewServer()
	s.Handle(func(stop <-chan struct{}) { <-stop })

	if err := shutdownWithin(t, s, time.Second); err != nil {
		t.Fatalf("first Shutdown() = %v, want nil", err)
	}
	if err := shutdownWithin(t, s, time.Second); err != nil {
		t.Fatalf("second Shutdown() = %v, want nil", err)
	}
}
