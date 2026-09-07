package quotacollector

import (
	"errors"
	"fmt"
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
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

var errShard = errors.New("shard is rebalancing")

// collectWithin runs Collect under a hard bound.
func collectWithin(t *testing.T, shards int, ask func(int) Report) (map[string]int64, error) {
	t.Helper()
	type result struct {
		totals map[string]int64
		err    error
	}
	done := make(chan result, 1)
	go func() {
		totals, err := Collect(shards, ask)
		done <- result{totals, err}
	}()
	select {
	case r := <-done:
		return r.totals, r.err
	case <-time.After(waitLimit):
		t.Fatal("Collect never returned")
		return nil, nil
	}
}

func TestCollectSumsHealthyShards(t *testing.T) {
	totals, err := collectWithin(t, 3, func(shard int) Report {
		return Report{Tenant: "acme", Used: int64(10 * (shard + 1))}
	})

	if err != nil {
		t.Fatalf("Collect() err = %v, want nil", err)
	}
	if got := totals["acme"]; got != 60 {
		t.Fatalf("acme total = %d, want 60", got)
	}
}

func TestCollectSeparatesTenants(t *testing.T) {
	totals, err := collectWithin(t, 4, func(shard int) Report {
		if shard%2 == 0 {
			return Report{Tenant: "acme", Used: 5}
		}
		return Report{Tenant: "globex", Used: 7}
	})

	if err != nil {
		t.Fatalf("Collect() err = %v, want nil", err)
	}
	if totals["acme"] != 10 || totals["globex"] != 14 {
		t.Fatalf("totals = %v, want acme 10 and globex 14", totals)
	}
}

// TestFailingShardDoesNotStrandTheOthers is the discriminator: one shard is
// rebalancing, and the healthy shards' goroutines must still be released.
func TestFailingShardDoesNotStrandTheOthers(t *testing.T) {
	const shards = 64

	base := runtime.NumGoroutine()

	totals, err := collectWithin(t, shards, func(shard int) Report {
		if shard == 0 {
			return Report{Tenant: "acme", Err: fmt.Errorf("shard 0: %w", errShard)}
		}
		return Report{Tenant: "acme", Used: 1}
	})

	if !errors.Is(err, errShard) {
		t.Fatalf("Collect() err = %v, want it to match errShard", err)
	}
	if got, want := totals["acme"], int64(shards-1); got != want {
		t.Fatalf("acme total = %d, want %d — the healthy shards' answers were thrown "+
			"away when the first failure arrived", got, want)
	}

	settle(t, "every shard goroutine to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}

// TestRepeatedChecksLeakNothing applies the pressure: this runs on a schedule,
// forever.
func TestRepeatedChecksLeakNothing(t *testing.T) {
	const checks, shards = 300, 16

	base := runtime.NumGoroutine()

	for i := 0; i < checks; i++ {
		totals, err := collectWithin(t, shards, func(shard int) Report {
			if shard%4 == 0 {
				return Report{Tenant: "acme", Err: errShard}
			}
			return Report{Tenant: "acme", Used: 2}
		})

		if !errors.Is(err, errShard) {
			t.Fatalf("check %d: err = %v, want errShard", i, err)
		}
		if got, want := totals["acme"], int64(2*(shards-shards/4)); got != want {
			t.Fatalf("check %d: acme total = %d, want %d", i, got, want)
		}
	}

	settle(t, "the shard goroutines to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}

// TestAllShardsFailing keeps the error path exact.
func TestAllShardsFailing(t *testing.T) {
	totals, err := collectWithin(t, 8, func(int) Report {
		return Report{Tenant: "acme", Err: errShard}
	})

	if !errors.Is(err, errShard) {
		t.Fatalf("Collect() err = %v, want errShard", err)
	}
	if got := totals["acme"]; got != 0 {
		t.Fatalf("acme total = %d, want 0", got)
	}
}
