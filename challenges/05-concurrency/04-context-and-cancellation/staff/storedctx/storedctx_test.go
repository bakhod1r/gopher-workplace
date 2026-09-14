package storedctx

import (
	"context"
	"errors"
	"runtime"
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

// waitForDone blocks until the call's context ends.
func waitForDone(ctx context.Context) error {
	<-ctx.Done()
	return ctx.Err()
}

func TestFetchRunsTheCall(t *testing.T) {
	c := NewClient(context.Background())
	defer c.Close()

	sentinel := errors.New("priced")
	err := c.Fetch(context.Background(), func(ctx context.Context) error {
		if ctx.Err() != nil {
			t.Error("the call started with a finished context")
		}
		return sentinel
	})

	if !errors.Is(err, sentinel) {
		t.Fatalf("Fetch() = %v, want %v", err, sentinel)
	}
}

// TestRequestCancellationEndsTheCall is the discriminator: the request that
// made the call goes away while the shared client stays healthy.
func TestRequestCancellationEndsTheCall(t *testing.T) {
	c := NewClient(context.Background())
	defer c.Close()

	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan error, 1)
	go func() { done <- c.Fetch(ctx, waitForDone) }()

	time.Sleep(10 * time.Millisecond)
	cancel()

	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Fetch() = %v, want Canceled", err)
		}
	case <-time.After(waitLimit):
		t.Fatal("the call ignored its request's cancellation — a shared client's own " +
			"context is not the request's")
	}
}

// TestRequestDeadlineEndsTheCall covers the deadline form.
func TestRequestDeadlineEndsTheCall(t *testing.T) {
	c := NewClient(context.Background())
	defer c.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	done := make(chan error, 1)
	go func() { done <- c.Fetch(ctx, waitForDone) }()

	select {
	case err := <-done:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("Fetch() = %v, want DeadlineExceeded", err)
		}
	case <-time.After(waitLimit):
		t.Fatal("the call outlived its request's deadline")
	}
}

// TestClientShutdownEndsInFlightCalls keeps the other half of the contract: the
// client's own lifetime still bounds every call it is running.
func TestClientShutdownEndsInFlightCalls(t *testing.T) {
	const calls = 200

	base := runtime.NumGoroutine()

	c := NewClient(context.Background())

	done := make(chan error, calls)
	for i := 0; i < calls; i++ {
		go func() { done <- c.Fetch(context.Background(), waitForDone) }()
	}

	time.Sleep(20 * time.Millisecond)
	c.Close()

	for i := 0; i < calls; i++ {
		select {
		case err := <-done:
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("call %d: Fetch() = %v, want Canceled", i, err)
			}
		case <-time.After(waitLimit):
			t.Fatalf("call %d outlived the client that was closed under it", i)
		}
	}

	settle(t, "the calls to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}
