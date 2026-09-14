// Package growthdoublingbug — Gopher Workplace challenge.
package growthdoublingbug

// Buffer is a hand-rolled append buffer used on the log encoder's hot path.
// It owns its own growth policy so the cost of building one record is
// predictable, and it instruments that growth so regressions are visible.
type Buffer struct {
	buf []byte

	// BytesCopied is the total number of bytes moved by every reallocation so
	// far. Building an n-byte record must copy O(n) bytes in total, not O(n^2).
	BytesCopied int
	// Grows counts the reallocations.
	Grows int
}

// NewBuffer returns an empty buffer.
//
// Examples:
//
//	NewBuffer().Len() => 0
func NewBuffer() *Buffer { return &Buffer{} }

// Append adds p to the buffer, reallocating if it does not fit.
//
// Examples:
//
//	b := NewBuffer(); b.Append([]byte("hi")); b.String() => "hi"
//	b := NewBuffer(); b.Append([]byte("a")); b.Append([]byte("b")); b.String() => "ab"
//	b := NewBuffer(); b.Append(make([]byte, 100000)); b.Len() => 100000
func (b *Buffer) Append(p []byte) {
	if len(b.buf)+len(p) > cap(b.buf) {
		b.grow(len(b.buf) + len(p))
	}
	b.buf = append(b.buf, p...)
}

// AppendString adds s to the buffer.
//
// Examples:
//
//	b := NewBuffer(); b.AppendString("hi"); b.String() => "hi"
func (b *Buffer) AppendString(s string) {
	if len(b.buf)+len(s) > cap(b.buf) {
		b.grow(len(b.buf) + len(s))
	}
	b.buf = append(b.buf, s...)
}

// grow reallocates the backing array so it holds at least need bytes.
func (b *Buffer) grow(need int) {
	// CHANGE CODE BELOW THIS LINE
	newCap := cap(b.buf) + 64
	for newCap < need {
		newCap += 64
	}
	// CHANGE CODE ABOVE THIS LINE
	next := make([]byte, len(b.buf), newCap)
	b.BytesCopied += copy(next, b.buf)
	b.Grows++
	b.buf = next
}

// Bytes returns the accumulated bytes.
func (b *Buffer) Bytes() []byte { return b.buf }

// String returns the accumulated bytes as a string.
func (b *Buffer) String() string { return string(b.buf) }

// Len is the number of bytes in the buffer.
func (b *Buffer) Len() int { return len(b.buf) }

// Cap is the capacity of the backing array.
func (b *Buffer) Cap() int { return cap(b.buf) }

// Reset empties the buffer, keeping the backing array and the counters.
//
// Examples:
//
//	b := NewBuffer(); b.AppendString("hi"); b.Reset(); b.Len() => 0
func (b *Buffer) Reset() { b.buf = b.buf[:0] }
