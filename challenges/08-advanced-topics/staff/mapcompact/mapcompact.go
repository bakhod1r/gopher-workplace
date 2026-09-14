// Package mapcompact — Gopher Workplace challenge.
package mapcompact

import "maps"

// threshold is the number of entries below which a map is small enough
// that rebuilding it is always cheap.
const threshold = 1024

// Compact returns a map holding the same entries, rebuilt into fresh
// buckets when the old map is mostly empty.
//
// A Go map never releases the buckets it grew into, so a map that once held
// a million entries still holds that memory after they are deleted. Rebuilding
// is the only way to reclaim it.
//
// Examples:
//
//	a map grown to 1e6 and emptied to 3 entries => a new small map
func Compact(m map[string]int) map[string]int {
	panic("not implemented")
}
