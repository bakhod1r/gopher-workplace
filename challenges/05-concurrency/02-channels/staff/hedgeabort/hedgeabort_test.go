package hedgeabort

import (
	"runtime"
	"strconv"
	"sync/atomic"
	"testing"
	"time"
)

func names(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = "replica-" + strconv.Itoa(i)
	}
	return out
}

// waitAborted polls until n replicas have observed the abort, and reports the
// shortfall rather than waiting forever.
func waitAborted(t *testing.T, aborted *atomic.Int64, n int64) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if aborted.Load() >= n {
			return
		}
		runtime.Gosched()
	}
	t.Fatalf("%d replicas observed the abort, want %d — the signal reached only some of them", aborted.Load(), n)
}

func waitGoroutines(t *testing.T, limit int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if runtime.NumGoroutine() <= limit {
			return
		}
		runtime.Gosched()
	}
	t.Fatalf("%d goroutines still running, want <= %d: losing replicas were never aborted", runtime.NumGoroutine(), limit)
}

// asker returns an ask func where only winner answers; every other replica
// blocks until it is aborted, exactly as a real in-flight request would.
func asker(winner string, aborted *atomic.Int64) func(string, <-chan struct{}) (string, bool) {
	return func(replica string, abort <-chan struct{}) (string, bool) {
		if replica == winner {
			return "value-" + replica, true
		}
		<-abort
		aborted.Add(1)
		return "", false
	}
}

func TestQuery(t *testing.T) {
	cases := []struct {
		name     string
		replicas []string
		winner   string
		wantOK   bool
	}{
		{"single_replica", names(1), "replica-0", true},
		{"first_wins", names(4), "replica-0", true},
		{"last_wins", names(4), "replica-3", true},
		{"wide_fanout", names(32), "replica-7", true},
		{"very_wide_fanout", names(256), "replica-200", true},
		{"no_replicas", nil, "", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			base := runtime.NumGoroutine()
			var aborted atomic.Int64

			got, ok := Query(tc.replicas, asker(tc.winner, &aborted))
			if ok != tc.wantOK {
				t.Fatalf("ok = %v, want %v", ok, tc.wantOK)
			}
			if !tc.wantOK {
				waitGoroutines(t, base+2)
				return
			}
			if got.Replica != tc.winner {
				t.Errorf("Replica = %q, want %q", got.Replica, tc.winner)
			}
			if want := "value-" + tc.winner; got.Value != want {
				t.Errorf("Value = %q, want %q", got.Value, want)
			}
			waitGoroutines(t, base+2)
		})
	}
}

// TestEveryLoserIsAborted states the contract directly: all n-1 losing
// replicas must observe the abort, not just one of them.
func TestEveryLoserIsAborted(t *testing.T) {
	const n = 64
	base := runtime.NumGoroutine()
	var aborted atomic.Int64

	if _, ok := Query(names(n), asker("replica-0", &aborted)); !ok {
		t.Fatal("Query reported no answer")
	}
	waitAborted(t, &aborted, n-1)
	waitGoroutines(t, base+2)
}

// TestRepeatedQueriesDoNotLeak is the resource ceiling: a thousand hedged
// queries must leave the goroutine count where it started.
func TestRepeatedQueriesDoNotLeak(t *testing.T) {
	const rounds, fanout = 1000, 8
	base := runtime.NumGoroutine()

	for i := 0; i < rounds; i++ {
		var aborted atomic.Int64
		got, ok := Query(names(fanout), asker("replica-3", &aborted))
		if !ok || got.Replica != "replica-3" {
			t.Fatalf("round %d: got %+v, %v", i, got, ok)
		}
		// Aborted losers unwind concurrently, so each round waits — briefly —
		// for them to finish. Correct code drains every round; a leak never
		// does, and the very first round reports it.
		limit := base + 8
		deadline := time.Now().Add(2 * time.Second)
		for runtime.NumGoroutine() > limit && time.Now().Before(deadline) {
			runtime.Gosched()
		}
		if runtime.NumGoroutine() > limit {
			t.Fatalf("round %d: %d goroutines still live, want <= %d — losers are accumulating",
				i, runtime.NumGoroutine(), limit)
		}
	}
	waitGoroutines(t, base+2)
}

// TestSlowLosersStillAbort has the losers do real work before checking the
// abort, so the signal must still be waiting for them when they look.
func TestSlowLosersStillAbort(t *testing.T) {
	const n = 32
	base := runtime.NumGoroutine()
	var aborted atomic.Int64

	ask := func(replica string, abort <-chan struct{}) (string, bool) {
		if replica == "replica-1" {
			return "value-" + replica, true
		}
		for i := 0; i < 100; i++ {
			runtime.Gosched()
		}
		<-abort
		aborted.Add(1)
		return "", false
	}

	if _, ok := Query(names(n), ask); !ok {
		t.Fatal("Query reported no answer")
	}
	waitAborted(t, &aborted, n-1)
	waitGoroutines(t, base+2)
}
