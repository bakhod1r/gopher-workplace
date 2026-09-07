package sleepcancel

import (
	"context"
	"errors"
	"runtime"
	"sync"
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

func TestBackoffWaitsTheFullDuration(t *testing.T) {
	start := time.Now()

	if err := Backoff(context.Background(), 30*time.Millisecond); err != nil {
		t.Fatalf("Backoff() = %v, want nil", err)
	}

	if elapsed := time.Since(start); elapsed < 25*time.Millisecond {
		t.Fatalf("Backoff returned after %v, want about 30ms — the wait must actually "+
			"happen", elapsed)
	}
}

func TestBackoffOnAnAlreadyDoneContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	done := make(chan error, 1)
	go func() { done <- Backoff(ctx, 5*time.Second) }()

	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Backoff() = %v, want Canceled", err)
		}
	case <-time.After(waitLimit):
		t.Fatal("Backoff waited out its full duration on an already-cancelled context")
	}
}

// TestCancelInterruptsALongBackoff is the discriminator: the shutdown arrives
// while the worker is deep inside a long backoff.
func TestCancelInterruptsALongBackoff(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan error, 1)
	go func() { done <- Backoff(ctx, 5*time.Second) }()

	time.Sleep(20 * time.Millisecond)
	start := time.Now()
	cancel()

	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Backoff() = %v, want Canceled", err)
		}
		if elapsed := time.Since(start); elapsed > time.Second {
			t.Fatalf("Backoff returned %v after the cancel, want immediately", elapsed)
		}
	case <-time.After(waitLimit):
		t.Fatal("Backoff ignored the cancellation — the shutdown waits for the full " +
			"backoff and the orchestrator kills the process instead")
	}
}

// TestFleetDrainsPromptly is the pressure test: every worker is inside a long
// backoff when the restart begins, and the whole fleet must drain at once.
func TestFleetDrainsPromptly(t *testing.T) {
	const workers = 500

	base := runtime.NumGoroutine()

	ctx, cancel := context.WithCancel(context.Background())

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = Backoff(ctx, 5*time.Second)
		}()
	}

	drained := make(chan struct{})
	go func() {
		wg.Wait()
		close(drained)
	}()

	time.Sleep(20 * time.Millisecond)
	cancel()

	select {
	case <-drained:
	case <-time.After(waitLimit):
		t.Fatal("the fleet did not drain — the workers are sleeping through the shutdown")
	}

	settle(t, "the workers to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}

// TestDeadlineEndsTheBackoff covers the deadline form.
func TestDeadlineEndsTheBackoff(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	done := make(chan error, 1)
	go func() { done <- Backoff(ctx, 5*time.Second) }()

	select {
	case err := <-done:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("Backoff() = %v, want DeadlineExceeded", err)
		}
	case <-time.After(waitLimit):
		t.Fatal("Backoff outlived the context deadline")
	}
}
