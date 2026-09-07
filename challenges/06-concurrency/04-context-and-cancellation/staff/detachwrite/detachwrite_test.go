package detachwrite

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

type ctxKey struct{}

func TestFlushRunsOnALiveRequest(t *testing.T) {
	ran := false

	err := FlushAudit(context.Background(), time.Minute, func(ctx context.Context) error {
		ran = true
		return ctx.Err()
	})

	if err != nil {
		t.Fatalf("FlushAudit() = %v, want nil", err)
	}
	if !ran {
		t.Fatal("the audit write never ran")
	}
}

// TestFlushSurvivesACancelledRequest is the discriminator: the client hung up
// before the record was written.
func TestFlushSurvivesACancelledRequest(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	ran := false
	err := FlushAudit(ctx, time.Minute, func(ctx context.Context) error {
		ran = true
		return ctx.Err()
	})

	if !ran {
		t.Fatal("the audit write never ran — a disconnected client is not a reason for " +
			"a missing audit record")
	}
	if err != nil {
		t.Fatalf("FlushAudit() = %v, want nil — the write ran with a context that was "+
			"already cancelled", err)
	}
}

// TestFlushSurvivesAnExpiredRequest covers the deadline form of the same thing.
func TestFlushSurvivesAnExpiredRequest(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Nanosecond)
	defer cancel()
	<-ctx.Done()

	done := make(chan error, 1)
	go func() {
		done <- FlushAudit(ctx, 500*time.Millisecond, func(ctx context.Context) error {
			select {
			case <-time.After(20 * time.Millisecond):
				return ctx.Err()
			case <-ctx.Done():
				return ctx.Err()
			}
		})
	}()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("FlushAudit() = %v, want nil — the expired request deadline still "+
				"bounded the audit write", err)
		}
	case <-time.After(waitLimit):
		t.Fatal("FlushAudit never returned")
	}
}

// TestFlushKeepsTheRequestValues pins the other half: the record still has to be
// attributable to the request it came from.
func TestFlushKeepsTheRequestValues(t *testing.T) {
	ctx := context.WithValue(context.Background(), ctxKey{}, "acme")
	cancelled, cancel := context.WithCancel(ctx)
	cancel()

	var seen any
	if err := FlushAudit(cancelled, time.Minute, func(ctx context.Context) error {
		seen = ctx.Value(ctxKey{})
		return nil
	}); err != nil {
		t.Fatalf("FlushAudit() = %v, want nil", err)
	}

	if seen != "acme" {
		t.Fatalf("the audit context carried tenant %v, want %q — the record cannot be "+
			"attributed", seen, "acme")
	}
}

// TestFlushIsStillBounded keeps the budget honest: a hanging write must not
// block forever just because it was detached.
func TestFlushIsStillBounded(t *testing.T) {
	base := runtime.NumGoroutine()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	done := make(chan error, 1)
	go func() {
		done <- FlushAudit(ctx, 30*time.Millisecond, func(ctx context.Context) error {
			<-ctx.Done()
			return ctx.Err()
		})
	}()

	select {
	case err := <-done:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("FlushAudit() = %v, want DeadlineExceeded", err)
		}
	case <-time.After(waitLimit):
		t.Fatal("the detached audit write is not bounded by its budget")
	}

	settle(t, "the audit write to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}
