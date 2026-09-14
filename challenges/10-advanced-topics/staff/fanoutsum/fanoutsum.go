// Package fanoutsum — Gopher Workplace challenge.
package fanoutsum

import "sync"

// Sum adds nums using the given number of goroutines.
//
// Each worker accumulates into storage only it touches and the totals are
// combined once at the end, so no shared counter is contended.
//
// Examples:
//
//	Sum([]int{1, 2, 3}, 2) => 6
func Sum(nums []int, workers int) int {
	panic("not implemented")
}
