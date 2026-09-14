package rederivebackground

import (
	"context"
	"errors"
	"runtime"
	"testing"
	"time"
)

// waitLimit bounds every wait in this file: running out is reported as a
// failure, never left to hang.
const waitLimit = 2 * time.Second

// settle yields until cond holds, failing the test instead of hanging.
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

var errUpstream = errors.New("upstream refused")

// callBounded runs Call on its own goroutine so a call that never returns is
// reported as a failure instead of hanging the suite.
func callBounded(t *testing.T, ctx context.Context, attempts int, perAttempt time.Duration, do Attempt) error {
	t.Helper()
	out := make(chan error, 1)
	go func() { out <- Call(ctx, attempts, perAttempt, do) }()
	select {
	case err := <-out:
		return err
	case <-time.After(waitLimit):
		t.Fatal("Call never returned after its caller was cancelled: the attempt context " +
			"does not inherit the caller's cancellation")
		return nil
	}
}

// blockUntilDone models a network attempt: it runs until its own context ends.
func blockUntilDone(ctx context.Context, attempt int) error {
	<-ctx.Done()
	return ctx.Err()
}

func TestCall(t *testing.T) {
	cases := []struct {
		name     string
		attempts int
		do       Attempt
		want     error
		wantRuns int
	}{
		{"first_attempt_succeeds", 3, nil, nil, 1},
		{"succeeds_on_third", 3, nil, nil, 3},
		{"every_attempt_fails", 2, nil, ErrAttemptsExhausted, 2},
		{"no_attempts_allowed", 0, nil, ErrAttemptsExhausted, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runs := 0
			succeedOn := 0
			switch tc.name {
			case "first_attempt_succeeds":
				succeedOn = 1
			case "succeeds_on_third":
				succeedOn = 3
			}
			do := func(ctx context.Context, attempt int) error {
				runs++
				if _, ok := ctx.Deadline(); !ok {
					t.Errorf("attempt %d ran without a per-attempt deadline", attempt)
				}
				if attempt == succeedOn {
					return nil
				}
				return errUpstream
			}

			err := callBounded(t, context.Background(), tc.attempts, time.Hour, do)
			if !errors.Is(err, tc.want) {
				t.Fatalf("Call() error = %v, want %v", err, tc.want)
			}
			if runs != tc.wantRuns {
				t.Errorf("attempts run = %d, want %d", runs, tc.wantRuns)
			}
		})
	}
}

// TestCallerCancellationReachesTheAttempt is the core regression: the caller
// gives up while an attempt is in flight, and the attempt must end with it.
func TestCallerCancellationReachesTheAttempt(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	entered := make(chan struct{})

	do := func(attemptCtx context.Context, attempt int) error {
		close(entered)
		<-attemptCtx.Done()
		return attemptCtx.Err()
	}

	out := make(chan error, 1)
	go func() { out <- Call(ctx, 3, time.Hour, do) }()

	select {
	case <-entered:
	case <-time.After(waitLimit):
		t.Fatal("the first attempt never started")
	}
	cancel()

	select {
	case err := <-out:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Call() error = %v, want context.Canceled", err)
		}
	case <-time.After(waitLimit):
		t.Fatal("Call never returned after cancellation: the attempt context was derived from " +
			"context.Background() instead of the caller's context")
	}
}

// TestAbandonedCallsLeaveNothingRunning is the pressure test: 20_000 callers
// give up while their attempt is in flight. Every attempt must end and the
// goroutine count must return to its baseline.
func TestAbandonedCallsLeaveNothingRunning(t *testing.T) {
	const requests = 20_000

	base := runtime.NumGoroutine()
	done := make(chan error, requests)

	for i := 0; i < requests; i++ {
		ctx, cancel := context.WithCancel(context.Background())
		cancel() // the caller is already gone
		go func() { done <- Call(ctx, 3, time.Hour, blockUntilDone) }()
	}

	for i := 0; i < requests; i++ {
		select {
		case err := <-done:
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("call %d: error = %v, want context.Canceled", i, err)
			}
		case <-time.After(waitLimit):
			t.Fatalf("only %d of %d abandoned calls returned: their attempts never saw the "+
				"caller's cancellation", i, requests)
		}
	}

	settle(t, "the attempt goroutines to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}
