package retryexpiry

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

func TestSuccessStopsTheRetries(t *testing.T) {
	calls := 0

	err := Do(context.Background(), 5, func(context.Context) error {
		calls++
		if calls < 3 {
			return ErrUnavailable
		}
		return nil
	})

	if err != nil {
		t.Fatalf("Do() = %v, want nil", err)
	}
	if calls != 3 {
		t.Fatalf("made %d attempts, want 3", calls)
	}
}

func TestPermanentErrorIsNotRetried(t *testing.T) {
	permanent := errors.New("malformed request")
	calls := 0

	err := Do(context.Background(), 5, func(context.Context) error {
		calls++
		return permanent
	})

	if !errors.Is(err, permanent) {
		t.Fatalf("Do() = %v, want %v", err, permanent)
	}
	if calls != 1 {
		t.Fatalf("made %d attempts on a permanent error, want 1", calls)
	}
}

func TestAttemptsRunOut(t *testing.T) {
	calls := 0

	err := Do(context.Background(), 4, func(context.Context) error {
		calls++
		return ErrUnavailable
	})

	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("Do() = %v, want %v", err, ErrUnavailable)
	}
	if calls != 4 {
		t.Fatalf("made %d attempts, want 4", calls)
	}
}

// TestCallerGoneStopsTheRetries is the discriminator: the backend is failing and
// the caller gives up in the middle of it.
func TestCallerGoneStopsTheRetries(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	calls := 0
	err := Do(ctx, 100, func(ctx context.Context) error {
		calls++
		if calls == 2 {
			cancel()
		}
		return ErrUnavailable
	})

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Do() = %v, want context.Canceled — the caller is gone and the answer "+
			"has nowhere to go", err)
	}
	if calls != 2 {
		t.Fatalf("made %d attempts after the caller gave up, want 2 — every extra one is "+
			"load on a backend that is already failing", calls)
	}
}

// TestDeadlineStopsTheRetries covers the deadline form, including a backend that
// reports the expiry itself.
func TestDeadlineStopsTheRetries(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	calls := 0
	err := Do(ctx, 1_000, func(ctx context.Context) error {
		calls++
		select {
		case <-ctx.Done():
			return fmt.Errorf("shard 3: %w: %w", ErrUnavailable, ctx.Err())
		case <-time.After(5 * time.Millisecond):
			return ErrUnavailable
		}
	})

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Do() = %v, want DeadlineExceeded", err)
	}
	if calls > 20 {
		t.Fatalf("made %d attempts in 20ms of budget, want a handful", calls)
	}
}
