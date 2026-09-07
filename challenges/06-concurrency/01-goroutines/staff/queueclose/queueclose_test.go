package queueclose

import (
	"fmt"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

func records(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("rec-%07d", i)
	}
	return out
}

// settled waits, bounded, for the goroutine count to fall back to the baseline.
func settled(baseline int) int {
	deadline := time.Now().Add(3 * time.Second)
	last := runtime.NumGoroutine()
	for time.Now().Before(deadline) {
		last = runtime.NumGoroutine()
		if last <= baseline {
			return last
		}
		runtime.Gosched()
	}
	return last
}

func TestIngestBatch(t *testing.T) {
	cases := []struct {
		name         string
		records      []string
		workers      int
		refuseAt     int // 1-based offered record that is refused, 0 = never
		wantAccepted int
		wantRefused  bool
	}{
		{"empty", nil, 4, 0, 0, false},
		{"no_workers", records(8), 0, 0, 0, false},
		{"accepts_everything", records(500), 1, 0, 500, false},
		{"refuses_first", records(500), 1, 1, 0, true},
		{"refuses_midway", records(500), 1, 100, 99, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var offered atomic.Int64
			accept := func(string) bool {
				return tc.refuseAt == 0 || offered.Add(1) != int64(tc.refuseAt)
			}
			accepted, refused := IngestBatch(tc.records, tc.workers, accept)
			if accepted != tc.wantAccepted {
				t.Errorf("accepted = %d, want %d", accepted, tc.wantAccepted)
			}
			if refused != tc.wantRefused {
				t.Errorf("refused = %v, want %v", refused, tc.wantRefused)
			}
		})
	}
}

// TestIngestBatchStopsProducers is the graded constraint: with 50,000 records
// and 32 producers still sending, the consumer's shutdown must stop them
// without killing the process, and must leave no goroutine behind.
func TestIngestBatchStopsProducers(t *testing.T) {
	const (
		n        = 50_000
		workers  = 32
		refuseAt = 1_000
	)

	baseline := settled(runtime.NumGoroutine())

	var offered atomic.Int64
	accept := func(string) bool {
		return offered.Add(1) != refuseAt
	}

	accepted, refused := IngestBatch(records(n), workers, accept)
	if !refused {
		t.Fatalf("refused = false, want true")
	}
	if accepted != refuseAt-1 {
		t.Fatalf("accepted = %d, want %d", accepted, refuseAt-1)
	}
	if got := settled(baseline); got > baseline {
		t.Fatalf("%d goroutines still alive after the ingest wound down (baseline %d)", got, baseline)
	}
}
