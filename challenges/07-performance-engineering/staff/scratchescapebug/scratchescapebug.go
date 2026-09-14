// Package scratchescapebug — Gopher Workplace challenge.
package scratchescapebug

import "strconv"

// Encoder renders integers to decimal for a hot logging path. The digits are
// built in a fixed-size array declared inside Encode so it lives on the stack
// and costs nothing; the encoder also remembers the last value it rendered.
//
// Keeping the last value is where the scratch array can lose its stack
// allocation: whatever the compiler sees stored in the encoder must outlive
// the call, so it has to go on the heap.
type Encoder struct {
	last []byte
	n    int
}

// NewEncoder builds an encoder with room to remember one rendered value.
//
// Examples:
//
//	NewEncoder().Count() => 0
func NewEncoder() *Encoder {
	return &Encoder{last: make([]byte, 0, 24)}
}

// Encode renders n in decimal and records it as the last value seen.
//
// Examples:
//
//	NewEncoder().Encode(42)      => "42"
//	NewEncoder().Encode(-7)      => "-7"
//	NewEncoder().Encode(1234567) => "1234567"
func (e *Encoder) Encode(n int) string {
	var scratch [24]byte
	b := strconv.AppendInt(scratch[:0], int64(n), 10)
	// CHANGE CODE BELOW THIS LINE
	e.last = b
	// CHANGE CODE ABOVE THIS LINE
	e.n++
	return string(b)
}

// Last returns the most recently encoded value.
//
// Examples:
//
//	e := NewEncoder(); e.Encode(9); e.Last() => "9"
func (e *Encoder) Last() string { return string(e.last) }

// Count reports how many values have been encoded.
func (e *Encoder) Count() int { return e.n }

// EncodeAll renders a batch and returns the rendered strings.
//
// Examples:
//
//	NewEncoder().EncodeAll([]int{1, 2}) => ["1" "2"]
func (e *Encoder) EncodeAll(ns []int) []string {
	out := make([]string, 0, len(ns))
	for _, n := range ns {
		out = append(out, e.Encode(n))
	}
	return out
}
