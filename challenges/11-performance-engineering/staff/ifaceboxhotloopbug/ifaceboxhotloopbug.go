// Package ifaceboxhotloopbug — Gopher Workplace challenge.
package ifaceboxhotloopbug

// Sum adds every sample value. It runs once per profile row over millions of
// samples, so it must not allocate at all.
//
// Examples:
//
//	Sum([1 2 3]) => 6
func Sum(values []int64) int64 {
	// CHANGE CODE BELOW THIS LINE
	var acc any = int64(0)
	for _, v := range values {
		acc = acc.(int64) + v
	}
	return acc.(int64)
	// CHANGE CODE ABOVE THIS LINE
}
