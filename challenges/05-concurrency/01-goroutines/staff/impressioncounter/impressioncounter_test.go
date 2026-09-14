package impressioncounter

import (
	"fmt"
	"testing"
)

func length(event string) int64 { return int64(len(event)) }

func batch(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("imp-%d", i%7)
	}
	return out
}

func want(events []string) int64 {
	var total int64
	for _, e := range events {
		total += length(e)
	}
	return total
}

func TestTallyImpressions(t *testing.T) {
	cases := []struct {
		name    string
		events  []string
		workers int
	}{
		{"empty", nil, 4},
		{"no_workers", batch(10), 0},
		{"single_event", batch(1), 4},
		{"fewer_events_than_workers", batch(3), 8},
		{"uneven_split", batch(1001), 8},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := want(tc.events)
			if tc.workers <= 0 {
				w = 0
			}
			if got := TallyImpressions(tc.events, length, tc.workers); got != w {
				t.Fatalf("TallyImpressions() = %d, want %d", got, w)
			}
		})
	}
}

// TestTallyImpressionsUnderLoad is the graded constraint: at ingest scale the
// tally must still be exact. A shared counter updated without synchronisation
// loses updates the moment two workers land on the same cache line, and the
// race detector reports the write itself.
func TestTallyImpressionsUnderLoad(t *testing.T) {
	const n = 200_000
	events := batch(n)
	w := want(events)

	for _, workers := range []int{2, 8, 32} {
		got := TallyImpressions(events, length, workers)
		if got != w {
			t.Fatalf("with %d workers TallyImpressions() = %d, want %d — %d units were lost", workers, got, w, w-got)
		}
	}
}
