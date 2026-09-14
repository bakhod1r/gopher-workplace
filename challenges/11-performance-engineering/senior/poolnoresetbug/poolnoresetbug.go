// Package poolnoresetbug — Gopher Workplace challenge.
package poolnoresetbug

import (
	"bytes"
	"sync"
)

// Encoder renders short records, recycling its scratch buffers through a pool
// so a hot loop does not allocate a new one per record.
type Encoder struct {
	pool sync.Pool
}

// NewEncoder returns a ready Encoder.
func NewEncoder() *Encoder {
	return &Encoder{pool: sync.Pool{New: func() any { return new(bytes.Buffer) }}}
}

// Encode renders one record as "key=value;" and returns it as a fresh string.
// Buffers are taken from and returned to the pool, so the content of a
// previous record must never appear in a later one.
//
// Examples:
//
//	Encode("a", "1") => "a=1;"
func (e *Encoder) Encode(key, value string) string {
	buf := e.pool.Get().(*bytes.Buffer)
	// CHANGE CODE BELOW THIS LINE
	defer e.pool.Put(buf)
	// CHANGE CODE ABOVE THIS LINE
	buf.WriteString(key)
	buf.WriteByte('=')
	buf.WriteString(value)
	buf.WriteByte(';')
	return buf.String()
}
