package stagetimeout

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

func items(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}
	return out
}

// work returns a do that takes d per item and respects its context.
func work(d time.Duration) func(context.Context, int) error {
	return func(ctx context.Context, item int) error {
		select {
		case <-time.After(d):
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

func TestFastItemsAllSucceed(t *testing.T) {
	got := Process(context.Background(), items(20), 50*time.Millisecond, work(time.Millisecond))

	if len(got) != 20 {
		t.Fatalf("got %d results, want 20", len(got))
	}
	for i, err := range got {
		if err != nil {
			t.Fatalf("item %d: %v, want nil", i, err)
		}
	}
}

// TestLongBatchDoesNotExhaustTheBudget is the discriminator: every item is well
// inside its own SLA, and there are a lot of them.
func TestLongBatchDoesNotExhaustTheBudget(t *testing.T) {
	const n = 200

	base := runtime.NumGoroutine()

	got := Process(context.Background(), items(n), 50*time.Millisecond, work(time.Millisecond))

	for i, err := range got {
		if err != nil {
			t.Fatalf("item %d failed with %v although it took 1ms against a 50ms "+
				"per-item budget — the whole batch shared one item's budget", i, err)
		}
	}

	settle(t, "the stage to leave nothing running",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}

// TestStuckItemIsCancelled keeps the SLA real.
func TestStuckItemIsCancelled(t *testing.T) {
	const n = 5

	got := Process(context.Background(), items(n), 20*time.Millisecond, func(ctx context.Context, item int) error {
		if item == 2 {
			<-ctx.Done()
			return ctx.Err()
		}
		return nil
	})

	if !errors.Is(got[2], context.DeadlineExceeded) {
		t.Fatalf("item 2 = %v, want DeadlineExceeded", got[2])
	}
	for i, err := range got {
		if i == 2 {
			continue
		}
		if err != nil {
			t.Fatalf("item %d = %v, want nil — one stuck item must not fail its "+
				"neighbours", i, err)
		}
	}
}

// TestCallerCancellationStillApplies keeps the outer bound.
func TestCallerCancellationStillApplies(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan []error, 1)
	go func() {
		done <- Process(ctx, items(100), time.Hour, func(ctx context.Context, item int) error {
			if item == 0 {
				cancel()
			}
			<-ctx.Done()
			return ctx.Err()
		})
	}()

	select {
	case got := <-done:
		if !errors.Is(got[0], context.Canceled) {
			t.Fatalf("item 0 = %v, want Canceled", got[0])
		}
	case <-time.After(waitLimit):
		t.Fatal("Process ignored the caller's cancellation")
	}
}
