package latencybuckets

import (
	"testing"
)

func samples(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}
	return out
}

func want(in []int, buckets int) []int64 {
	out := make([]int64, buckets)
	for _, v := range in {
		out[v%buckets]++
	}
	return out
}

func check(t *testing.T, got []int64, in []int, buckets int) {
	t.Helper()
	w := want(in, buckets)
	if len(got) != len(w) {
		t.Fatalf("histogram has %d buckets, want %d", len(got), len(w))
	}
	var gotTotal, wantTotal int64
	for i := range w {
		gotTotal += got[i]
		wantTotal += w[i]
	}
	if gotTotal != wantTotal {
		t.Fatalf("histogram holds %d samples, want %d — %d were lost", gotTotal, wantTotal, wantTotal-gotTotal)
	}
	for i := range w {
		if got[i] != w[i] {
			t.Fatalf("histogram[%d] = %d, want %d", i, got[i], w[i])
		}
	}
}

func TestBuildHistogram(t *testing.T) {
	cases := []struct {
		name      string
		latencies []int
		buckets   int
		workers   int
	}{
		{"empty", nil, 8, 4},
		{"no_buckets", samples(10), 0, 4},
		{"no_workers", samples(10), 8, 0},
		{"single_worker", samples(1000), 8, 1},
		{"single_bucket", samples(64), 1, 1},
		{"uneven_split", samples(101), 8, 8},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := BuildHistogram(tc.latencies, tc.buckets, tc.workers)
			if len(tc.latencies) == 0 || tc.buckets <= 0 || tc.workers <= 0 {
				if got != nil {
					t.Fatalf("BuildHistogram() = %v, want nil", got)
				}
				return
			}
			check(t, got, tc.latencies, tc.buckets)
		})
	}
}

// TestBuildHistogramUnderLoad is the graded constraint: half a million samples
// binned by many workers must all be accounted for. Shared bucket counters
// incremented without synchronisation lose samples and race.
func TestBuildHistogramUnderLoad(t *testing.T) {
	const (
		n       = 500_000
		buckets = 16
	)
	in := samples(n)

	for _, workers := range []int{2, 8, 32} {
		check(t, BuildHistogram(in, buckets, workers), in, buckets)
	}
}
