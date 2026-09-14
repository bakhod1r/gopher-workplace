package shardrebalance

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

func TestAssignAndRelease(t *testing.T) {
	cases := []struct {
		name        string
		assigns     []string
		release     []string
		wantHeld    int
		wantLive    int64
		wantRetired int64
	}{
		{"single_shard", []string{"s1"}, nil, 1, 1, 0},
		{"two_shards", []string{"s1", "s2"}, nil, 2, 2, 0},
		{"reassign_same_shard", []string{"s1", "s1"}, nil, 1, 1, 1},
		{"reassign_three_times", []string{"s1", "s1", "s1"}, nil, 1, 1, 2},
		{"release_shard", []string{"s1"}, []string{"s1"}, 0, 0, 1},
		{"release_unknown_shard", []string{"s1"}, []string{"s9"}, 1, 1, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := NewCoordinator()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			for _, s := range tc.assigns {
				c.Assign(ctx, s)
			}
			for _, s := range tc.release {
				c.Release(s)
			}

			settle(t, "the retired leases to drain",
				func() bool { return c.Retired() == tc.wantRetired })
			settle(t, "the live lease count to settle",
				func() bool { return c.Live() == tc.wantLive })
			if got := c.Held(); got != tc.wantHeld {
				t.Errorf("Held() = %d, want %d", got, tc.wantHeld)
			}
		})
	}
}

// TestRebalanceRetiresEveryPreviousLease is the pressure test: one shard is
// rebalanced 10_000 times under a parent that never goes away. Every lease but
// the last must be retired, and the goroutine count must come back to its
// baseline once the shard is released.
func TestRebalanceRetiresEveryPreviousLease(t *testing.T) {
	const rebalances = 10_000

	base := runtime.NumGoroutine()
	c := NewCoordinator()
	parent := context.Background()

	for i := 0; i < rebalances; i++ {
		c.Assign(parent, "orders")
	}

	settle(t, "the replaced leases to retire", func() bool {
		return c.Retired() == int64(rebalances-1) && c.Live() == 1
	})

	c.Release("orders")

	settle(t, "the last lease to retire", func() bool { return c.Live() == 0 })
	settle(t, "the monitor goroutines to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })

	if got := c.Retired(); got != rebalances {
		t.Fatalf("Retired() = %d after %d rebalances, want %d: replaced leases were dropped "+
			"from the map without being cancelled", got, rebalances, rebalances)
	}
}

// TestManyShardsReleaseCleanly rebalances a whole shard map.
func TestManyShardsReleaseCleanly(t *testing.T) {
	const (
		shards = 500
		rounds = 20
	)

	base := runtime.NumGoroutine()
	c := NewCoordinator()
	parent := context.Background()

	for r := 0; r < rounds; r++ {
		for s := 0; s < shards; s++ {
			c.Assign(parent, fmt.Sprintf("shard-%d", s))
		}
	}
	for s := 0; s < shards; s++ {
		c.Release(fmt.Sprintf("shard-%d", s))
	}

	settle(t, "every lease to retire", func() bool { return c.Live() == 0 })
	settle(t, "the monitor goroutines to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
	if got := c.Held(); got != 0 {
		t.Errorf("Held() = %d, want 0", got)
	}
}
