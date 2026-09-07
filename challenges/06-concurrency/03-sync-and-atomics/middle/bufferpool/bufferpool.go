// Package bufferpool — Gopher Workplace challenge.
package bufferpool

import (
	"strconv"
	"sync"
	"sync/atomic"
)

// Encoder formats access-log lines on the response path. Every request builds
// a short line and throws the scratch buffer away, which at a few hundred
// thousand requests a second is pure garbage-collector pressure. A sync.Pool
// lets each request borrow a buffer that an earlier request already grew to
// the right size, and hand it back afterwards.
type Encoder struct {
	pool   sync.Pool
	size   int
	allocs atomic.Int64
	lines  atomic.Int64
}

// appendStatus writes the decimal status code onto buf without allocating a
// temporary string, and returns the possibly-regrown buffer.
func appendStatus(buf []byte, status int) []byte {
	return strconv.AppendInt(buf, int64(status), 10)
}

// NewEncoder returns an Encoder whose pooled buffers start with room for size
// bytes. A size of zero or less collapses to 64.
//
// The pool's New func must allocate a *[]byte — a pointer, so that handing the
// buffer back does not allocate — and must count the allocation.
//
// Examples:
//
//	NewEncoder(64).Allocs() => 0   // nothing built until the first Encode
func NewEncoder(size int) *Encoder {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Encode formats one access-log line as "route status\n" using a pooled
// buffer, and returns it to the pool before returning. The returned string
// must not alias the buffer.
//
// Examples:
//
//	NewEncoder(64).Encode("/orders", 200)  => "/orders 200\n"
//	NewEncoder(64).Encode("/", 503)        => "/ 503\n"
func (e *Encoder) Encode(route string, status int) string {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Allocs returns how many buffers the pool has had to allocate. Reuse keeps
// this far below the number of encoded lines.
func (e *Encoder) Allocs() int64 {
	return e.allocs.Load()
}

// Lines returns how many lines have been encoded.
func (e *Encoder) Lines() int64 {
	return e.lines.Load()
}
