// Package poolbytes — Gopher Workplace challenge.
package poolbytes

import (
	"strconv"
	"sync"
)

var pool = sync.Pool{New: func() any { return make([]byte, 0, 32) }}

// Format renders n in decimal using a scratch buffer from a pool.
//
// The pool holds pointers so that returning a buffer to it does not itself
// allocate.
//
// Examples:
//
//	Format(1234) => "1234"
func Format(n int) string {
	// CHANGE CODE BELOW THIS LINE
	b := pool.Get().([]byte)
	b = strconv.AppendInt(b[:0], int64(n), 10)
	s := string(b)
	pool.Put(b)
	return s
	// CHANGE CODE ABOVE THIS LINE
}
