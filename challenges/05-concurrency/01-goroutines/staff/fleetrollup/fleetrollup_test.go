package fleetrollup

import (
	"fmt"
	"testing"
)

func cpu(host string) int64 { return int64(len(host)) }

func fleet(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("host-%07d", i)
	}
	return out
}

func want(hosts []string) int64 {
	var total int64
	for _, h := range hosts {
		total += cpu(h)
	}
	return total
}

func check(t *testing.T, total int64, subtotals []int64, hosts []string) {
	t.Helper()
	if w := want(hosts); total != w {
		t.Fatalf("total = %d, want %d — %d CPU seconds were counted before the workers finished", total, w, w-total)
	}
	var sum int64
	for _, s := range subtotals {
		sum += s
	}
	if sum != total {
		t.Fatalf("subtotals sum to %d but the total is %d", sum, total)
	}
}

func TestRollUpFleet(t *testing.T) {
	cases := []struct {
		name    string
		hosts   []string
		workers int
	}{
		{"empty", nil, 4},
		{"no_workers", fleet(8), 0},
		{"single_host", fleet(1), 4},
		{"single_worker", fleet(500), 1},
		{"uneven_split", fleet(101), 8},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			total, subtotals := RollUpFleet(tc.hosts, tc.workers, cpu)
			if len(tc.hosts) == 0 || tc.workers <= 0 {
				if total != 0 || subtotals != nil {
					t.Fatalf("RollUpFleet() = %d, %v, want 0, nil", total, subtotals)
				}
				return
			}
			check(t, total, subtotals, tc.hosts)
		})
	}
}

// TestRollUpFleetUnderLoad is the graded constraint: at fleet scale the rollup
// must add up. Reading the subtotals before the workers have written them is
// both a data race and an answer assembled from zero values.
func TestRollUpFleetUnderLoad(t *testing.T) {
	const n = 200_000
	hosts := fleet(n)

	for _, workers := range []int{2, 8, 32} {
		total, subtotals := RollUpFleet(hosts, workers, cpu)
		check(t, total, subtotals, hosts)
	}
}
