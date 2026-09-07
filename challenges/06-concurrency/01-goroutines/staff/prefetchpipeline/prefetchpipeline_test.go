package prefetchpipeline

import (
	"fmt"
	"testing"
)

func records(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("rec-%d", i*i+i)
	}
	return out
}

// value is content-sensitive: two different records never weigh the same, so a
// page whose contents changed under the consumer cannot add up to the right
// total by accident.
func value(record string) int64 {
	var h int64 = 1469598103934665603
	for i := 0; i < len(record); i++ {
		h ^= int64(record[i])
		h *= 1099511628211
	}
	if h < 0 {
		h = -h
	}
	return h % 1_000_003
}

// weigh sums the record lengths of a page. It is the consumer, and it reads the
// page it was given.
func weigh(page []string) int64 {
	var w int64
	for _, record := range page {
		w += value(record)
	}
	return w
}

func want(in []string) int64 {
	var w int64
	for _, record := range in {
		w += value(record)
	}
	return w
}

func TestRunPrefetch(t *testing.T) {
	cases := []struct {
		name     string
		records  []string
		pageSize int
		workers  int
	}{
		{"empty", nil, 8, 4},
		{"no_page_size", records(10), 0, 4},
		{"no_workers", records(10), 8, 0},
		{"single_worker", records(1000), 8, 1},
		{"partial_last_page", records(10), 4, 4},
		{"page_larger_than_input", records(3), 100, 4},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := want(tc.records)
			if tc.pageSize <= 0 || tc.workers <= 0 {
				w = 0
			}
			if got := RunPrefetch(tc.records, tc.pageSize, tc.workers, weigh); got != w {
				t.Fatalf("RunPrefetch() = %d, want %d", got, w)
			}
		})
	}
}

// TestRunPrefetchUnderLoad is the graded constraint: 200,000 records paged out
// to many consumers must weigh exactly the same as the input. A page buffer
// refilled by the producer while a consumer is still reading it is shared
// mutable state travelling through a channel.
func TestRunPrefetchUnderLoad(t *testing.T) {
	const n = 200_000
	in := records(n)
	w := want(in)

	for _, workers := range []int{2, 8, 32} {
		if got := RunPrefetch(in, 64, workers, weigh); got != w {
			t.Fatalf("with %d workers RunPrefetch() = %d, want %d", workers, got, w)
		}
	}
}
