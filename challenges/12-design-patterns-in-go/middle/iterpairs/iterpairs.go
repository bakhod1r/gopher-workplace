// Package iterpairs — Gopher Workplace challenge.
package iterpairs

import "iter"

// Pairs returns an iterator over the adjacent pairs of s: (s[0], s[1]),
// (s[1], s[2]), and so on. A slice shorter than two elements yields nothing.
//
// Pairs must stop as soon as the consumer stops: when yield reports false, the
// iterator returns without producing anything else.
//
// Examples:
//
//	for a, b := range Pairs([]int{1, 2, 3}) { ... }  // (1, 2), (2, 3)
//	for a, b := range Pairs([]int{1}) { ... }        // no iterations
func Pairs(s []int) iter.Seq2[int, int] {
	// TODO(candidate): yield adjacent pairs, stopping when yield returns false.
	panic("not implemented")
}

// Limit returns an iterator over at most the first n pairs of seq.
//
// Limit is lazy: it pulls exactly as many pairs from seq as it yields, and never
// more. Once n pairs have been delivered it stops seq by reporting false to it.
// For n <= 0 the returned iterator yields nothing and must not touch seq at all.
//
// Examples:
//
//	Limit(Pairs([]int{1, 2, 3, 4}), 1)  // yields (1, 2) only
//	Limit(Pairs([]int{1, 2}), 0)        // yields nothing, seq is never started
func Limit(seq iter.Seq2[int, int], n int) iter.Seq2[int, int] {
	// TODO(candidate): forward at most n pairs, then stop the upstream sequence.
	panic("not implemented")
}

// Count reports how many pairs seq yields.
//
// Examples:
//
//	Count(Pairs([]int{1, 2, 3}))  => 2
func Count(seq iter.Seq2[int, int]) int {
	// TODO(candidate): range over seq and count the iterations.
	panic("not implemented")
}
