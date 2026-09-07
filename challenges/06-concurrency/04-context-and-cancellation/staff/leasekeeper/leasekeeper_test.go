package leasekeeper

import (
	"context"
	"runtime"
	"sync/atomic"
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

func TestLeaseReleasesExactlyOnce(t *testing.T) {
	cases := []struct {
		name   string
		acts   []string // "close" or "cancel"
		waitFn bool
	}{
		{"close_only", []string{"close"}, false},
		{"cancel_only", []string{"cancel"}, true},
		{"close_twice", []string{"close", "close"}, false},
		{"cancel_then_close", []string{"cancel", "close"}, true},
		{"close_then_cancel", []string{"close", "cancel"}, false},
		{"cancel_twice_then_close", []string{"cancel", "cancel", "close"}, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			var returned int64
			l := Acquire(ctx, func() { atomic.AddInt64(&returned, 1) })

			for _, act := range tc.acts {
				switch act {
				case "close":
					l.Close()
				case "cancel":
					cancel()
				}
			}

			if tc.waitFn {
				settle(t, "the cancellation hook to run", func() bool { return l.Released() >= 1 })
			}
			settle(t, "the lease to settle on a single release",
				func() bool { return l.Released() == 1 })

			if got := l.Released(); got != 1 {
				t.Fatalf("Released() = %d, want exactly 1", got)
			}
			if got := atomic.LoadInt64(&returned); got != 1 {
				t.Fatalf("the pool slot was returned %d times, want exactly 1", got)
			}
		})
	}
}

// TestPoolSlotsAreNotDoubleReturned is the pressure test: 100_000 requests
// take a lease under one long-lived parent and close it normally, and then the
// server shuts the parent down. Not one slot may be returned twice.
func TestPoolSlotsAreNotDoubleReturned(t *testing.T) {
	const requests = 100_000

	base := runtime.NumGoroutine()
	parent, cancelParent := context.WithCancel(context.Background())
	defer cancelParent()

	var returned int64
	leases := make([]*Lease, requests)
	for i := range leases {
		leases[i] = Acquire(parent, func() { atomic.AddInt64(&returned, 1) })
	}
	for _, l := range leases {
		l.Close()
	}

	cancelParent() // the server shuts down and sweeps every request context

	settle(t, "the shutdown sweep to finish",
		func() bool { return runtime.NumGoroutine() <= base+8 })

	if got := atomic.LoadInt64(&returned); got != requests {
		t.Fatalf("the pool got %d releases for %d leases: closing a lease and then cancelling "+
			"its context returned the same slot twice", got, requests)
	}
	for i, l := range leases {
		if got := l.Released(); got != 1 {
			t.Fatalf("lease %d: Released() = %d, want 1", i, got)
		}
	}
}
