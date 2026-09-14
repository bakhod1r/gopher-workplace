package deadlinesplit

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

func TestStepBudget(t *testing.T) {
	cases := []struct {
		name      string
		remaining time.Duration
		steps     int
		reserve   time.Duration
		want      time.Duration
		wantErr   error
	}{
		{"plenty_of_room", time.Second, 4, 100 * time.Millisecond, 225 * time.Millisecond, nil},
		{"reserve_taken_once", 100 * time.Millisecond, 4, 50 * time.Millisecond, 12500 * time.Microsecond, nil},
		{"single_step", time.Second, 1, 100 * time.Millisecond, 900 * time.Millisecond, nil},
		{"tight_but_usable", 60 * time.Millisecond, 5, 50 * time.Millisecond, 2 * time.Millisecond, nil},
		{"reserve_eats_everything", 40 * time.Millisecond, 4, 50 * time.Millisecond, 0, ErrNoBudget},
		{"nothing_left", 0, 4, 10 * time.Millisecond, 0, ErrNoBudget},
		{"already_overdue", -5 * time.Millisecond, 4, time.Millisecond, 0, ErrNoBudget},
		{"no_steps", time.Second, 0, time.Millisecond, 0, ErrNoBudget},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := StepBudget(tc.remaining, tc.steps, tc.reserve)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("StepBudget(%v, %d, %v) error = %v, want %v",
					tc.remaining, tc.steps, tc.reserve, err, tc.wantErr)
			}
			if got != tc.want {
				t.Fatalf("StepBudget(%v, %d, %v) = %v, want %v",
					tc.remaining, tc.steps, tc.reserve, got, tc.want)
			}
			if err == nil && got <= 0 {
				t.Fatalf("StepBudget returned a budget of %v: a step context built from it "+
					"is expired before the step starts", got)
			}
		})
	}
}

func TestStepContext(t *testing.T) {
	t.Run("live_child_from_tight_parent", func(t *testing.T) {
		parent, cancelParent := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancelParent()

		ctx, cancel, err := StepContext(parent, 4, 50*time.Millisecond)
		if err != nil {
			t.Fatalf("StepContext() error = %v, want nil", err)
		}
		defer cancel()
		if err := ctx.Err(); err != nil {
			t.Fatalf("step context is already %v: the per-step budget underflowed", err)
		}
		if _, ok := ctx.Deadline(); !ok {
			t.Fatal("step context has no deadline, want the per-step budget")
		}
	})

	t.Run("parent_without_deadline", func(t *testing.T) {
		ctx, cancel, err := StepContext(context.Background(), 4, time.Second)
		if err != nil {
			t.Fatalf("StepContext() error = %v, want nil", err)
		}
		defer cancel()
		if _, ok := ctx.Deadline(); ok {
			t.Error("step context has a deadline, want none from a parent without one")
		}
		if err := ctx.Err(); err != nil {
			t.Errorf("ctx.Err() = %v, want nil", err)
		}
	})

	t.Run("expired_parent", func(t *testing.T) {
		parent, cancelParent := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
		defer cancelParent()

		if _, _, err := StepContext(parent, 4, time.Millisecond); !errors.Is(err, ErrNoBudget) {
			t.Fatalf("StepContext() error = %v, want ErrNoBudget", err)
		}
	})
}

// TestStepContextsReleaseUnderPressure is the pressure test: 100_000 step
// contexts are derived and cancelled. Every one must be live when handed out
// and cancelled afterwards, and the goroutine count must stay bounded.
func TestStepContextsReleaseUnderPressure(t *testing.T) {
	const steps = 100_000

	base := runtime.NumGoroutine()
	parent, cancelParent := context.WithTimeout(context.Background(), time.Hour)
	defer cancelParent()

	for i := 0; i < steps; i++ {
		ctx, cancel, err := StepContext(parent, 8, time.Second)
		if err != nil {
			t.Fatalf("step %d: StepContext() error = %v, want nil", i, err)
		}
		if err := ctx.Err(); err != nil {
			t.Fatalf("step %d: context handed out already %v", i, err)
		}
		cancel()
		if err := ctx.Err(); !errors.Is(err, context.Canceled) {
			t.Fatalf("step %d: ctx.Err() = %v after cancel, want context.Canceled", i, err)
		}
	}

	settle(t, "the timer goroutines to drain",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}
