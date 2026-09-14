// Package resetlenbug — Gopher Workplace challenge.
package resetlenbug

import "strconv"

// Encoder builds one output record at a time into a buffer that is reused
// across records: Reset makes the encoder empty again without giving the
// memory back.
type Encoder struct {
	buf []byte
}

// NewEncoder builds an encoder with room for a typical record.
//
// Examples:
//
//	NewEncoder().Len() => 0
func NewEncoder() *Encoder {
	return &Encoder{buf: make([]byte, 0, 256)}
}

// Reset empties the encoder for the next record, keeping the buffer it has
// already grown so encoding a stream stays allocation-free.
//
// Examples:
//
//	e := NewEncoder(); e.AppendInt(1); e.Reset(); e.Len() => 0
func (e *Encoder) Reset() {
	// CHANGE CODE BELOW THIS LINE
	e.buf = nil
	// CHANGE CODE ABOVE THIS LINE
}

// AppendInt appends a decimal integer to the current record.
//
// Examples:
//
//	e := NewEncoder(); e.AppendInt(42); e.String() => "42"
func (e *Encoder) AppendInt(n int) {
	e.buf = strconv.AppendInt(e.buf, int64(n), 10)
}

// AppendByte appends one raw byte to the current record.
func (e *Encoder) AppendByte(c byte) { e.buf = append(e.buf, c) }

// String returns the current record.
func (e *Encoder) String() string { return string(e.buf) }

// Len reports the length of the current record.
func (e *Encoder) Len() int { return len(e.buf) }

// Cap reports the capacity the encoder is holding for reuse.
func (e *Encoder) Cap() int { return cap(e.buf) }
