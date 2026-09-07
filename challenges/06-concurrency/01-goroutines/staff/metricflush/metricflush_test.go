package metricflush

import (
	"testing"
)

func samples(n int) []float64 {
	out := make([]float64, n)
	for i := range out {
		out[i] = float64(i)
	}
	return out
}

// sink records how many batches it was given and how large the largest one was.
type sink struct {
	calls    int
	accepted int
	largest  int
}

func (s *sink) flush(batch []float64) int {
	s.calls++
	s.accepted += len(batch)
	if len(batch) > s.largest {
		s.largest = len(batch)
	}
	return len(batch)
}

func TestExportSamples(t *testing.T) {
	cases := []struct {
		name      string
		samples   []float64
		workers   int
		batchSize int
		wantCalls int
	}{
		{"empty", nil, 4, 100, 0},
		{"no_workers", samples(10), 0, 4, 0},
		{"no_batch_size", samples(10), 4, 0, 0},
		{"exact_multiple", samples(8), 2, 4, 2},
		{"partial_last_batch", samples(10), 2, 4, 3},
		{"batch_larger_than_input", samples(3), 2, 100, 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var s sink
			got := ExportSamples(tc.samples, tc.workers, tc.batchSize, s.flush)

			wantAccepted := len(tc.samples)
			if tc.workers <= 0 || tc.batchSize <= 0 {
				wantAccepted = 0
			}
			if got != wantAccepted {
				t.Fatalf("ExportSamples() = %d, want %d", got, wantAccepted)
			}
			if s.calls != tc.wantCalls {
				t.Errorf("flush called %d times, want %d", s.calls, tc.wantCalls)
			}
			if tc.batchSize > 0 && s.largest > tc.batchSize {
				t.Errorf("largest batch = %d, want at most %d", s.largest, tc.batchSize)
			}
		})
	}
}

// TestExportSamplesStaysBounded is the graded constraint: half a million samples
// must reach the sink in batches of at most batchSize. An exporter that buffers
// the whole stream before flushing holds the entire window in memory — fine in a
// unit test, fatal against a live feed.
func TestExportSamplesStaysBounded(t *testing.T) {
	const (
		n         = 500_000
		batchSize = 1_000
	)

	var s sink
	got := ExportSamples(samples(n), 8, batchSize, s.flush)

	if got != n {
		t.Fatalf("ExportSamples() = %d, want %d", got, n)
	}
	if s.accepted != n {
		t.Fatalf("sink accepted %d samples, want %d", s.accepted, n)
	}
	if s.largest > batchSize {
		t.Fatalf("largest batch = %d, want at most %d — the exporter buffers the whole stream", s.largest, batchSize)
	}
	if want := n / batchSize; s.calls != want {
		t.Fatalf("flush called %d times, want %d", s.calls, want)
	}
}
