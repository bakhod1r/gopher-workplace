// Package itermap — Gopher Workplace challenge.
package itermap

import "iter"

// SortedKeys returns an iterator over the keys of m in ascending order.
//
// Map iteration order in Go is deliberately randomised, so an iterator that
// wants a stable order has to impose one itself.
//
// Examples:
//
//	for k := range SortedKeys(map[string]int{"b": 1, "a": 2}) { ... }  // "a", "b"
//	for k := range SortedKeys(nil) { ... }                             // no iterations
func SortedKeys(m map[string]int) iter.Seq[string] {
	// TODO(candidate): return a function that yields the keys in ascending order.
	panic("not implemented")
}

// Sorted returns an iterator over the key/value pairs of m, ordered by key.
//
// Examples:
//
//	for k, v := range Sorted(map[string]int{"b": 1, "a": 2}) { ... }  // ("a", 2), ("b", 1)
func Sorted(m map[string]int) iter.Seq2[string, int] {
	// TODO(candidate): return a function that yields (key, value) pairs, key order.
	panic("not implemented")
}

// Total sums the values yielded by seq.
//
// Examples:
//
//	Total(Sorted(map[string]int{"a": 2, "b": 3}))  => 5
//	Total(Sorted(nil))                             => 0
func Total(seq iter.Seq2[string, int]) int {
	// TODO(candidate): range over seq, adding up the values.
	panic("not implemented")
}
