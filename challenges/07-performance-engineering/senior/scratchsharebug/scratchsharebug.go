// Package scratchsharebug — Gopher Workplace challenge.
package scratchsharebug

import "strconv"

// Formatter renders integers without allocating per call by keeping one
// scratch buffer alive across calls.
type Formatter struct {
	scratch []byte
}

// Format renders one integer as decimal bytes.
//
// Examples:
//
//	(&Formatter{}).Format(42) => []byte("42")
func (f *Formatter) Format(n int) []byte {
	f.scratch = strconv.AppendInt(f.scratch[:0], int64(n), 10)
	return append([]byte(nil), f.scratch...)
}

// FormatAll renders every integer. Each returned slice must hold its own
// value; the scratch buffer is an implementation detail that callers never see.
//
// Examples:
//
//	(&Formatter{}).FormatAll([]int{1, 2, 3}) => [][]byte{"1", "2", "3"}
func (f *Formatter) FormatAll(ns []int) [][]byte {
	out := make([][]byte, 0, len(ns))
	for _, n := range ns {
		f.scratch = strconv.AppendInt(f.scratch[:0], int64(n), 10)
		// CHANGE CODE BELOW THIS LINE
		out = append(out, f.scratch)
		// CHANGE CODE ABOVE THIS LINE
	}
	return out
}

// JoinAll renders every integer and joins them with sep.
//
// Examples:
//
//	(&Formatter{}).JoinAll([]int{1, 2}, ',') => "1,2"
func (f *Formatter) JoinAll(ns []int, sep byte) string {
	parts := f.FormatAll(ns)
	var out []byte
	for i, p := range parts {
		if i > 0 {
			out = append(out, sep)
		}
		out = append(out, p...)
	}
	return string(out)
}
