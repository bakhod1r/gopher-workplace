// Package iterfilter — Gopher Workplace challenge.
package iterfilter

import "iter"

// Filter returns a sequence of the values of seq for which keep reports true,
// in the original order.
//
// Filter is lazy: no value is read from seq until the returned sequence is
// ranged, and it reads only as far as its consumer does. When the consumer
// stops, Filter stops seq too.
//
// Examples:
//
//	Filter(Of(1, 2, 3, 4), even)  // yields 2, 4
//	Filter(Of(1, 3), even)        // yields nothing
func Filter(seq iter.Seq[int], keep func(int) bool) iter.Seq[int] {
	// TODO(candidate): yield only the values keep accepts, stopping when asked.
	panic("not implemented")
}

// Map returns a sequence of f applied to each value of seq, in order. It is lazy
// on the same terms as Filter: f runs once per value actually consumed.
//
// Examples:
//
//	Map(Of(1, 2), double)  // yields 2, 4
func Map(seq iter.Seq[int], f func(int) int) iter.Seq[int] {
	// TODO(candidate): yield f(v) for each v, stopping when asked.
	panic("not implemented")
}

// First returns the first value of seq and true, or 0 and false if seq yields
// nothing. It consumes exactly one value.
//
// Examples:
//
//	First(Of(7, 8))  => 7, true
//	First(Of())      => 0, false
func First(seq iter.Seq[int]) (int, bool) {
	// TODO(candidate): take the first value and stop the sequence.
	panic("not implemented")
}

// Of returns a sequence over the given values, in order.
//
// Examples:
//
//	Of(1, 2, 3)  // yields 1, 2, 3
func Of(values ...int) iter.Seq[int] {
	// TODO(candidate): yield each value in order, stopping when asked.
	panic("not implemented")
}
