package watchregistry

import (
	"context"
	"fmt"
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

func TestWatchAndUnwatch(t *testing.T) {
	cases := []struct {
		name      string
		unwatch   bool
		cancel    bool
		wantFired int64
		wantLen   int
	}{
		{"cancel_fires_callback", false, true, 1, 1},
		{"unwatch_then_cancel", true, true, 0, 0},
		{"unwatch_without_cancel", true, false, 0, 0},
		{"still_watching", false, false, 0, 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := NewRegistry()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			ran := make(chan struct{}, 1)
			r.Watch(ctx, "sub-1", func() { ran <- struct{}{} })
			if tc.unwatch {
				r.Unwatch("sub-1")
			}
			if tc.cancel {
				cancel()
			}

			if tc.wantFired > 0 {
				select {
				case <-ran:
				case <-time.After(waitLimit):
					t.Fatal("callback never ran after cancellation")
				}
			}
			settle(t, "the registry to reach its expected state",
				func() bool { return r.Fired() == tc.wantFired })
			if got := r.Len(); got != tc.wantLen {
				t.Errorf("Len() = %d, want %d", got, tc.wantLen)
			}
		})
	}
}

// TestUnwatchedSubscriptionsLeaveNoRegistration is the pressure test: a
// long-lived parent context outlives 100_000 subscriptions that come and go.
// When the parent is finally cancelled, not one stale registration may still
// be attached to it.
func TestUnwatchedSubscriptionsLeaveNoRegistration(t *testing.T) {
	const subscriptions = 100_000

	base := runtime.NumGoroutine()
	r := NewRegistry()
	parent, cancelParent := context.WithCancel(context.Background())
	defer cancelParent()

	for i := 0; i < subscriptions; i++ {
		id := fmt.Sprintf("sub-%d", i)
		r.Watch(parent, id, func() {})
		r.Unwatch(id)
	}
	if got := r.Len(); got != 0 {
		t.Fatalf("Len() = %d after every subscription was unwatched, want 0", got)
	}

	cancelParent()

	settle(t, "the cancellation storm to finish",
		func() bool { return runtime.NumGoroutine() <= base+8 })
	if got := r.Fired(); got != 0 {
		t.Fatalf("%d callbacks ran for subscriptions that were unwatched: their AfterFunc "+
			"registrations were never removed from the parent context", got)
	}
}
