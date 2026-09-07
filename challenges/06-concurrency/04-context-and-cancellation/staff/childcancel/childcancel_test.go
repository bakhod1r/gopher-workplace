package childcancel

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

// TestTheHandlerGetsALiveContext is the discriminator: a fresh request context
// must be usable, not already finished.
func TestTheHandlerGetsALiveContext(t *testing.T) {
	ctx, cancel := RequestContext(context.Background(), time.Minute)
	defer cancel()

	if err := ctx.Err(); err != nil {
		t.Fatalf("the request context is already %v — every handler would abort before "+
			"doing any work", err)
	}

	select {
	case <-ctx.Done():
		t.Fatal("the request context is already done")
	default:
	}
}

func TestBudgetIsApplied(t *testing.T) {
	ctx, cancel := RequestContext(context.Background(), 30*time.Millisecond)
	defer cancel()

	deadline, ok := ctx.Deadline()
	if !ok {
		t.Fatal("the request context has no deadline")
	}
	if remaining := time.Until(deadline); remaining <= 0 || remaining > time.Minute {
		t.Fatalf("the deadline is %v away, want about 30ms", remaining)
	}

	select {
	case <-ctx.Done():
		if !errors.Is(ctx.Err(), context.DeadlineExceeded) {
			t.Fatalf("ctx.Err() = %v, want DeadlineExceeded", ctx.Err())
		}
	case <-time.After(waitLimit):
		t.Fatal("the budget never expired")
	}
}

func TestCallerCancelEndsTheRequest(t *testing.T) {
	ctx, cancel := RequestContext(context.Background(), time.Hour)

	cancel()

	select {
	case <-ctx.Done():
		if !errors.Is(ctx.Err(), context.Canceled) {
			t.Fatalf("ctx.Err() = %v, want Canceled", ctx.Err())
		}
	case <-time.After(waitLimit):
		t.Fatal("the caller's cancel did not end the request context")
	}
}

func TestServerShutdownEndsTheRequest(t *testing.T) {
	server, shutdown := context.WithCancel(context.Background())

	ctx, cancel := RequestContext(server, time.Hour)
	defer cancel()

	shutdown()

	select {
	case <-ctx.Done():
		if !errors.Is(ctx.Err(), context.Canceled) {
			t.Fatalf("ctx.Err() = %v, want Canceled", ctx.Err())
		}
	case <-time.After(waitLimit):
		t.Fatal("the server's shutdown did not reach the request context")
	}
}

// TestManyRequestsReleaseTheirTimers keeps the resource side honest: each
// request's context must be released when its cancel is called.
func TestManyRequestsReleaseTheirTimers(t *testing.T) {
	const requests = 5_000

	base := runtime.NumGoroutine()

	server, shutdown := context.WithCancel(context.Background())
	defer shutdown()

	for i := 0; i < requests; i++ {
		ctx, cancel := RequestContext(server, time.Hour)
		if err := ctx.Err(); err != nil {
			t.Fatalf("request %d started with %v", i, err)
		}
		cancel()
	}

	settle(t, "the request contexts to be released",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}
