package snapshotpublish

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
)

func flags(n int, revision string) map[string]string {
	out := make(map[string]string, n)
	for i := 0; i < n; i++ {
		out[fmt.Sprintf("flag-%d", i)] = revision
	}
	return out
}

func TestSettings(t *testing.T) {
	cases := []struct {
		name    string
		initial map[string]string
		updates map[string]string
		key     string
		want    string
	}{
		{"reads_initial", flags(4, "v1"), nil, "flag-0", "v1"},
		{"applies_update", flags(4, "v1"), map[string]string{"flag-0": "v2"}, "flag-0", "v2"},
		{"adds_new_flag", flags(4, "v1"), map[string]string{"flag-9": "v2"}, "flag-9", "v2"},
		{"leaves_others", flags(4, "v1"), map[string]string{"flag-0": "v2"}, "flag-1", "v1"},
		{"missing_flag", flags(4, "v1"), nil, "nope", ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := NewSettings(tc.initial)
			s.Apply(tc.updates)
			if got := s.Snapshot()[tc.key]; got != tc.want {
				t.Fatalf("Snapshot()[%q] = %q, want %q", tc.key, got, tc.want)
			}
		})
	}
}

// TestSnapshotIsStable is the graded constraint: handlers read their snapshot
// while the reload loop publishes new revisions. A snapshot that is mutated in
// place is read and written at the same time — a data race, and the runtime's
// concurrent map iteration check may end the process outright.
func TestSnapshotIsStable(t *testing.T) {
	const (
		readers   = 32
		perReader = 2_000
		size      = 32
		reloads   = 500
	)

	s := NewSettings(flags(size, "v0"))

	var wg sync.WaitGroup
	var bad atomic.Int64
	start := make(chan struct{})

	for r := 0; r < readers; r++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for i := 0; i < perReader; i++ {
				snapshot := s.Snapshot()
				seen := 0
				for range snapshot {
					seen++
				}
				if seen != size {
					bad.Add(1)
				}
			}
		}()
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < reloads; i++ {
			s.Apply(flags(size, fmt.Sprintf("v%d", i+1)))
		}
	}()

	close(start)
	wg.Wait()

	if got := bad.Load(); got != 0 {
		t.Fatalf("%d snapshots changed size while a handler was reading them", got)
	}
	if got := len(s.Snapshot()); got != size {
		t.Fatalf("final snapshot holds %d flags, want %d", got, size)
	}
}
