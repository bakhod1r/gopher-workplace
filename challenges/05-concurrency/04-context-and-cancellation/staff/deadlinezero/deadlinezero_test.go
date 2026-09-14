package deadlinezero

import (
	"context"
	"testing"
	"time"
)

func TestBudgetFromADeadline(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	got := Budget(ctx)
	if got <= 4*time.Second || got > 5*time.Second {
		t.Fatalf("Budget() = %v, want about 5s", got)
	}
}

func TestBudgetOfAnExpiredContext(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Nanosecond)
	defer cancel()
	<-ctx.Done()

	if got := Budget(ctx); got != 0 {
		t.Fatalf("Budget() = %v, want 0", got)
	}
}

// TestBudgetWithoutADeadline is the discriminator: a caller with no deadline is
// ordinary traffic, not an expired request.
func TestBudgetWithoutADeadline(t *testing.T) {
	cases := []struct {
		name string
		ctx  context.Context
	}{
		{"background", context.Background()},
		{"todo", context.TODO()},
		{"values_only", context.WithValue(context.Background(), struct{}{}, 1)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Budget(tc.ctx); got != Fallback {
				t.Fatalf("Budget() = %v, want %v — a context with no deadline is not an "+
					"expired one, and this refuses every batch job", got, Fallback)
			}
		})
	}
}

// TestCancellableWithoutDeadline covers a cancellable context that still has no
// deadline of its own.
func TestCancellableWithoutDeadline(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if got := Budget(ctx); got != Fallback {
		t.Fatalf("Budget() = %v, want %v", got, Fallback)
	}
}

// TestNearestDeadlineWins checks the composed case: a child with a longer
// timeout still reports the parent's remaining time.
func TestNearestDeadlineWins(t *testing.T) {
	parent, cancelParent := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancelParent()

	child, cancelChild := context.WithTimeout(parent, time.Hour)
	defer cancelChild()

	got := Budget(child)
	if got <= time.Second || got > 2*time.Second {
		t.Fatalf("Budget() = %v, want about 2s", got)
	}
}
