package retrybudget

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
)

var errDeliver = errors.New("subscriber returned 500")

func cancelled() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

// deliverer builds a delivery func where "ok-*" succeeds immediately,
// "dead-*" always fails, and "flaky-N" fails its first N-1 attempts.
func deliverer() func(context.Context, string) error {
	var calls int

	return func(_ context.Context, endpoint string) error {
		calls++
		switch {
		case strings.HasPrefix(endpoint, "ok-"):
			return nil
		case strings.HasPrefix(endpoint, "flaky-"):
			if calls >= int(endpoint[len("flaky-")]-'0') {
				return nil
			}
			return errDeliver
		default:
			return errDeliver
		}
	}
}

func TestDeliverWithRetry(t *testing.T) {
	live := context.Background()

	cases := []struct {
		name     string
		ctx      context.Context
		endpoint string
		attempts int
		want     int
		wantErr  error
	}{
		{"first_try", live, "ok-a", 3, 1, nil},
		{"retry_until_healthy", live, "flaky-3", 5, 3, nil},
		{"budget_exhausted", live, "dead-a", 3, 3, errDeliver},
		{"attempts_floored", live, "ok-a", 0, 1, nil},
		{"single_attempt", live, "dead-a", 1, 1, errDeliver},
		{"already_cancelled", cancelled(), "ok-a", 3, 0, context.Canceled},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := DeliverWithRetry(tc.ctx, tc.endpoint, tc.attempts, deliverer())
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("DeliverWithRetry() error = %v, want %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("DeliverWithRetry() attempts = %d, want %d", got, tc.want)
			}
		})
	}
}

// TestDeliverWithRetryStopsWhenCancelled cancels the context from inside the
// third delivery — exactly what happens when the caller gives up mid-retry.
// The remaining budget must not be spent.
func TestDeliverWithRetryStopsWhenCancelled(t *testing.T) {
	const budget = 50

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var calls atomic.Int64
	deliver := func(context.Context, string) error {
		if calls.Add(1) == 3 {
			cancel()
		}
		return errDeliver
	}

	used, err := DeliverWithRetry(ctx, "dead-a", budget, deliver)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("DeliverWithRetry() error = %v, want %v", err, context.Canceled)
	}
	if n := calls.Load(); n > 4 {
		t.Errorf("deliver called %d times after cancellation at call 3, want the loop to stop", n)
	}
	if used > 4 {
		t.Errorf("attempts used = %d, want the loop to stop right after the cancellation", used)
	}
}
