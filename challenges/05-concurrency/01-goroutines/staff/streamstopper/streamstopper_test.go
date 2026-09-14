package streamstopper

import (
	"fmt"
	"sync/atomic"
	"testing"
)

func records(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("rec-%07d", i)
	}
	return out
}

func TestDrainStream(t *testing.T) {
	cases := []struct {
		name    string
		records []string
		workers int
		stopAt  int // 1-based handled record that rejects, 0 = never
		want    int
	}{
		{"empty", nil, 4, 0, 0},
		{"no_workers", records(10), 0, 0, 0},
		{"drains_everything", records(100), 1, 0, 100},
		{"single_record", records(1), 1, 0, 1},
		{"stops_immediately", records(100), 1, 1, 1},
		{"stops_midway", records(100), 1, 40, 40},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var seen atomic.Int64
			handle := func(string) bool {
				return tc.stopAt == 0 || seen.Add(1) < int64(tc.stopAt)
			}
			if got := DrainStream(tc.records, tc.workers, handle); got != tc.want {
				t.Fatalf("DrainStream() = %d, want %d", got, tc.want)
			}
		})
	}
}

// TestDrainStreamUnderLoad is the graded constraint: 200,000 records, 32
// workers, and a stop signal a thousand records in. The flag is read by every
// worker on every record and written by whichever one is rejected — under
// -race that is a data race, and without an ordering edge a worker is not
// guaranteed to observe the stop at all.
func TestDrainStreamUnderLoad(t *testing.T) {
	const (
		n       = 200_000
		workers = 32
		stopAt  = 1_000
	)

	var seen atomic.Int64
	handle := func(string) bool {
		return seen.Add(1) < stopAt
	}

	got := DrainStream(records(n), workers, handle)
	if got >= n {
		t.Fatalf("handled %d of %d records — the drain never observed the stop signal", got, n)
	}
	if got < stopAt {
		t.Fatalf("handled %d records, want at least %d before the stop", got, stopAt)
	}
}
