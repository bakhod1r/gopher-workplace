package hedgedreads

import (
	"errors"
	"runtime"
	"testing"
	"time"
)

const (
	readCount    = 20_000
	replicaCount = 3
)

func replica(value string) Replica {
	return func(key string) string { return value + ":" + key }
}

// settled waits, bounded, for the goroutine count to come back to the baseline.
func settled(before int) (int, bool) {
	deadline := time.Now().Add(2 * time.Second)
	for {
		now := runtime.NumGoroutine()
		if now <= before+2 {
			return now, true
		}
		if time.Now().After(deadline) {
			return now, false
		}
		runtime.Gosched()
	}
}

func TestHedgedRead(t *testing.T) {
	cases := []struct {
		name     string
		replicas []Replica
		want     map[string]bool
		wantErr  error
	}{
		{"no_replicas", nil, nil, ErrNoReplicas},
		{"single_replica", []Replica{replica("r0")}, map[string]bool{"r0:k": true}, nil},
		{"three_replicas", []Replica{replica("r0"), replica("r1"), replica("r2")},
			map[string]bool{"r0:k": true, "r1:k": true, "r2:k": true}, nil},
		{"duplicate_replicas", []Replica{replica("r0"), replica("r0")},
			map[string]bool{"r0:k": true}, nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := HedgedRead(tc.replicas, "k")
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("HedgedRead() error = %v, want %v", err, tc.wantErr)
			}
			if tc.wantErr != nil {
				return
			}
			if !tc.want[got] {
				t.Errorf("HedgedRead() = %q, want one of %v", got, tc.want)
			}
		})
	}
}

// TestHedgedReadDoesNotLeakLosers is the load case: every read starts
// replicaCount goroutines and keeps one answer. The losers must still be able
// to finish, or the read path leaks two goroutines per request.
func TestHedgedReadDoesNotLeakLosers(t *testing.T) {
	replicas := []Replica{replica("r0"), replica("r1"), replica("r2")}
	if len(replicas) != replicaCount {
		t.Fatalf("test setup: %d replicas, want %d", len(replicas), replicaCount)
	}

	before := runtime.NumGoroutine()

	for i := 0; i < readCount; i++ {
		if _, err := HedgedRead(replicas, "k"); err != nil {
			t.Fatalf("HedgedRead() error = %v, want nil", err)
		}
	}

	after, ok := settled(before)
	if !ok {
		t.Fatalf("goroutines after %d hedged reads = %d, started from %d — the losing replicas cannot exit", readCount, after, before)
	}
}
