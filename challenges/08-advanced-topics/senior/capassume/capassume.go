// Package capassume — Gopher Workplace challenge.
package capassume

// Add returns a slice holding s followed by v, without disturbing anything the
// caller can still see through s or through any slice sharing its array.
//
// append writes into spare capacity when there is any, so a slice with room
// beyond its length is not safe to append to on someone else's behalf.
//
// Examples:
//
//	base := make([]int, 2, 4); Add(base, 9) => [0 0 9], base[:3] unchanged
func Add(s []int, v int) []int {
	// CHANGE CODE BELOW THIS LINE
	return append(s, v)
	// CHANGE CODE ABOVE THIS LINE
}
