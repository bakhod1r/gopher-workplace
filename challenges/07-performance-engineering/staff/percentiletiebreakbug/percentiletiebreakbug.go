// Package percentiletiebreakbug — Gopher Workplace challenge.
package percentiletiebreakbug

import "sort"

// Percentile reports the nearest-rank percentile of vs for a whole percentile
// p in 1..100.
//
// Nearest rank means: sort ascending, then take the element at rank
// ceil(p/100 * n), counting from 1. Values outside 1..100 are clamped, and an
// empty input reports 0. The input is not modified.
//
// Examples:
//
//	Percentile([]int{1, 2, 3, 4}, 50)  => 2
//	Percentile([]int{1, 2, 3, 4}, 100) => 4
//	Percentile([]int{5}, 99)           => 5
func Percentile(vs []int, p int) int {
	if len(vs) == 0 {
		return 0
	}
	p = min(max(p, 1), 100)
	sorted := append([]int(nil), vs...)
	sort.Ints(sorted)

	n := len(sorted)
	// CHANGE CODE BELOW THIS LINE
	idx := p * n / 100
	// CHANGE CODE ABOVE THIS LINE
	idx = min(max(idx, 0), n-1)
	return sorted[idx]
}

// Report is a set of percentiles over one window of samples.
type Report struct {
	P50 int
	P90 int
	P99 int
	Max int
}

// Summarise reports the usual latency percentiles for vs.
//
// Examples:
//
//	Summarise([]int{1, 2, 3, 4}) => Report{P50: 2, P90: 4, P99: 4, Max: 4}
func Summarise(vs []int) Report {
	return Report{
		P50: Percentile(vs, 50),
		P90: Percentile(vs, 90),
		P99: Percentile(vs, 99),
		Max: Percentile(vs, 100),
	}
}

// RankOf reports the 1-based rank the nearest-rank rule uses for percentile p
// over n samples.
//
// Examples:
//
//	RankOf(4, 50)  => 2
//	RankOf(100, 1) => 1
//	RankOf(4, 100) => 4
func RankOf(n, p int) int {
	if n <= 0 {
		return 0
	}
	p = min(max(p, 1), 100)
	return (p*n + 99) / 100
}
