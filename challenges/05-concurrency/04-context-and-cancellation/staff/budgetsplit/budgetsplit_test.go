package budgetsplit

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

var errFlaky = errors.New("backend refused")

func TestRetryStopsOnSuccess(t *testing.T) {
	calls := 0

	err := Retry(context.Background(), time.Minute, 5, func(context.Context) error {
		calls++
		if calls < 3 {
			return errFlaky
		}
		return nil
	})

	if err != nil {
		t.Fatalf("Retry() = %v, want nil", err)
	}
	if calls != 3 {
		t.Fatalf("attempted %d times, want 3", calls)
	}
}

func TestRetryReportsTheLastError(t *testing.T) {
	calls := 0

	err := Retry(context.Background(), time.Minute, 4, func(context.Context) error {
		calls++
		return errFlaky
	})

	if !errors.Is(err, errFlaky) {
		t.Fatalf("Retry() = %v, want %v", err, errFlaky)
	}
	if calls != 4 {
		t.Fatalf("attempted %d times, want 4", calls)
	}
}

// TestHangingBackendCostsOneBudget is the discriminator: every attempt hangs,
// and the whole operation must still fit inside the budget the caller promised.
func TestHangingBackendCostsOneBudget(t *testing.T) {
	const total, attempts = 100 * time.Millisecond, 5

	base := runtime.NumGoroutine()

	done := make(chan time.Duration, 1)
	go func() {
		start := time.Now()
		_ = Retry(context.Background(), total, attempts, func(ctx context.Context) error {
			<-ctx.Done()
			return ctx.Err()
		})
		done <- time.Since(start)
	}()

	select {
	case elapsed := <-done:
		if elapsed > 3*total {
			t.Fatalf("the operation took %v against a %v budget — each attempt was given "+
				"the whole budget again", elapsed, total)
		}
	case <-time.After(waitLimit):
		t.Fatal("Retry never returned")
	}

	settle(t, "the attempts to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}

// TestAttemptsSeeShrinkingTime pins the mechanism: each attempt is bounded by
// what is left, so the deadlines do not move outwards.
func TestAttemptsSeeShrinkingTime(t *testing.T) {
	const total = 200 * time.Millisecond

	var deadlines []time.Time
	_ = Retry(context.Background(), total, 4, func(ctx context.Context) error {
		d, ok := ctx.Deadline()
		if !ok {
			t.Error("the attempt context has no deadline")
			return errFlaky
		}
		deadlines = append(deadlines, d)
		time.Sleep(20 * time.Millisecond)
		return errFlaky
	})

	if len(deadlines) < 2 {
		t.Fatalf("saw %d attempts, want at least 2", len(deadlines))
	}
	for i := 1; i < len(deadlines); i++ {
		if deadlines[i].After(deadlines[i-1].Add(5 * time.Millisecond)) {
			t.Fatalf("attempt %d's deadline is later than attempt %d's — the budget was "+
				"extended by retrying", i, i-1)
		}
	}
}

// TestRequestCancellationEndsTheRetries keeps the outer bound honest.
func TestRequestCancellationEndsTheRetries(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	calls := 0
	err := Retry(ctx, time.Minute, 100, func(context.Context) error {
		calls++
		if calls == 2 {
			cancel()
		}
		return errFlaky
	})

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Retry() = %v, want Canceled", err)
	}
	if calls != 2 {
		t.Fatalf("attempted %d times after cancellation, want 2", calls)
	}
}
