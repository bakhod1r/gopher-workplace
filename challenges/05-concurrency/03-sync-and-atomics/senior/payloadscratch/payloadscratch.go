// Package payloadscratch — Gopher Workplace challenge.
package payloadscratch

import "sync"

// Encoder serialises audit events onto a scratch buffer borrowed from a pool.
// Encoding happens on every event, so the byte slices are recycled instead of
// re-allocated.
type Encoder struct {
	pool sync.Pool
}

// NewEncoder returns an encoder with an empty scratch pool.
func NewEncoder() *Encoder {
	return &Encoder{
		pool: sync.Pool{
			New: func() any { return make([]byte, 0, 128) },
		},
	}
}

// Encode joins the fields with semicolons and returns the record. The scratch
// slice is borrowed from the pool, so it must never contribute anything from
// the record encoded before it.
//
// Examples:
//
//	e.Encode([]string{"a"})       => "a;"
//	e.Encode([]string{"a", "b"})  => "a;b;"
//	e.Encode(nil)                 => ""
func (e *Encoder) Encode(fields []string) string {
	buf := e.pool.Get().([]byte)
	// CHANGE CODE BELOW THIS LINE
	_ = cap(buf)
	// CHANGE CODE ABOVE THIS LINE
	for _, f := range fields {
		buf = append(buf, f...)
		buf = append(buf, ';')
	}
	out := string(buf)
	e.pool.Put(buf)
	return out
}
