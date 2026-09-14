package shardaggregator

import (
	"fmt"
	"testing"
)

func reports(n, shards int) []Report {
	out := make([]Report, n)
	for i := range out {
		out[i] = Report{Shard: fmt.Sprintf("shard-%d", i%shards), Rows: 1}
	}
	return out
}

func want(in []Report) map[string]int {
	out := make(map[string]int)
	for _, r := range in {
		out[r.Shard] += r.Rows
	}
	return out
}

func check(t *testing.T, got, w map[string]int) {
	t.Helper()
	if len(got) != len(w) {
		t.Fatalf("got %d shards, want %d", len(got), len(w))
	}
	for shard, rows := range w {
		if got[shard] != rows {
			t.Errorf("totals[%q] = %d, want %d", shard, got[shard], rows)
		}
	}
}

func TestAggregateShards(t *testing.T) {
	cases := []struct {
		name    string
		reports []Report
		workers int
	}{
		{"empty", nil, 4},
		{"no_workers", reports(10, 2), 0},
		{"single_report", reports(1, 1), 4},
		{"one_shard", reports(64, 1), 4},
		{"uneven_split", reports(101, 7), 8},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := want(tc.reports)
			if tc.workers <= 0 {
				w = map[string]int{}
			}
			check(t, AggregateShards(tc.reports, tc.workers), w)
		})
	}
}

// TestAggregateShardsUnderLoad is the graded constraint: at scanner scale every
// report must survive the merge. A read of the shared map performed outside the
// lock both loses updates and races with the writers holding it.
func TestAggregateShardsUnderLoad(t *testing.T) {
	const n = 200_000
	in := reports(n, 8)
	w := want(in)

	for _, workers := range []int{2, 8, 32} {
		got := AggregateShards(in, workers)
		total := 0
		for _, rows := range got {
			total += rows
		}
		if total != n {
			t.Fatalf("with %d workers the merge kept %d of %d reports", workers, total, n)
		}
		check(t, got, w)
	}
}
