package deadlineextend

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
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

// waitForDone blocks until the call context is finished and reports its error.
func waitForDone(ctx context.Context) error {
	<-ctx.Done()
	return ctx.Err()
}

func TestCallGetsItsOwnBudget(t *testing.T) {
	start := time.Now()

	err := Call(context.Background(), 20*time.Millisecond, waitForDone)

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Call() = %v, want DeadlineExceeded", err)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("the call took %v, want about 20ms", elapsed)
	}
}

func TestCallPassesTheResultThrough(t *testing.T) {
	sentinel := errors.New("backend said no")

	if err := Call(context.Background(), time.Minute, func(context.Context) error {
		return sentinel
	}); !errors.Is(err, sentinel) {
		t.Fatalf("Call() = %v, want %v", err, sentinel)
	}
}

// TestRequestDeadlineBoundsTheCall is the discriminator: the request is nearly
// out of time and the per-call budget is far longer.
func TestRequestDeadlineBoundsTheCall(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	done := make(chan error, 1)
	go func() { done <- Call(ctx, time.Hour, waitForDone) }()

	select {
	case err := <-done:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("Call() = %v, want DeadlineExceeded", err)
		}
	case <-time.After(waitLimit):
		t.Fatal("the downstream call outlived the request's deadline — connections are " +
			"held for a client that has gone home")
	}
}

// TestRequestCancellationStopsTheCall is the same rule expressed as an explicit
// cancel, at a scale where a leak per request would be visible.
func TestRequestCancellationStopsTheCall(t *testing.T) {
	const calls = 200

	base := runtime.NumGoroutine()

	for i := 0; i < calls; i++ {
		ctx, cancel := context.WithCancel(context.Background())

		started := make(chan struct{})
		done := make(chan error, 1)
		go func() {
			done <- Call(ctx, time.Hour, func(callCtx context.Context) error {
				close(started)
				return waitForDone(callCtx)
			})
		}()

		<-started
		cancel()

		select {
		case err := <-done:
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("call %d: Call() = %v, want Canceled", i, err)
			}
		case <-time.After(waitLimit):
			t.Fatalf("call %d never returned after the request was cancelled", i)
		}
	}

	settle(t, "the downstream calls to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}

// TestShorterBudgetStillApplies pins the other half of the contract: the
// per-call budget must still cut a call short inside a long-lived request.
func TestShorterBudgetStillApplies(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Hour)
	defer cancel()

	start := time.Now()
	if err := Call(ctx, 20*time.Millisecond, waitForDone); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Call() = %v, want DeadlineExceeded", err)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("the call took %v, want about 20ms", elapsed)
	}
}
