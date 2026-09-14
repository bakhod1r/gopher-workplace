// Package poolputaliasbug — Gopher Workplace challenge.
package poolputaliasbug

import "sync"

// Encoder renders records through pooled buffers.
type Encoder struct {
	pool sync.Pool
}

// NewEncoder returns a ready Encoder.
func NewEncoder() *Encoder {
	e := &Encoder{}
	e.pool.New = func() any { b := make([]byte, 0, 64); return &b }
	return e
}

// Encode renders "<key>:<value>" and returns the bytes. The scratch buffer
// goes back to the pool before Encode returns, so what the caller receives
// must not be memory the pool can hand out again.
//
// Examples:
//
//	Encode("a","1") => "a:1", unaffected by later calls
func (e *Encoder) Encode(key, value string) []byte {
	bp := e.pool.Get().(*[]byte)
	buf := (*bp)[:0]
	buf = append(buf, key...)
	buf = append(buf, ':')
	buf = append(buf, value...)
	// CHANGE CODE BELOW THIS LINE
	out := buf
	// CHANGE CODE ABOVE THIS LINE
	*bp = buf
	e.pool.Put(bp)
	return out
}
