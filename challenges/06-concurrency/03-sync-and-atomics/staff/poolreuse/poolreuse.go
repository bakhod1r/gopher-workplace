// Package poolreuse — Gopher Workplace challenge.
package poolreuse

import (
	"strconv"
	"sync"
)

// Renderer renders row batches into the wire format. Rendering is on the hot
// path and the rendered bytes are handed straight to the socket, so the scratch
// buffers come from a pool rather than the allocator and the result is *not*
// copied.
//
// The contract is ownership: the bytes returned by Render belong to the caller
// until it calls Release. Returning a buffer to the pool while somebody is still
// reading it hands the same memory to the next caller, who overwrites it — and
// the first caller ships whatever the second one happened to write.
type Renderer struct {
	pool sync.Pool
}

// NewRenderer returns a renderer with an empty buffer pool.
func NewRenderer() *Renderer {
	return &Renderer{
		pool: sync.Pool{New: func() any {
			b := make([]byte, 0, 64)
			return &b
		}},
	}
}

// Release returns a rendered buffer to the pool. The caller must not touch the
// bytes afterwards.
func (r *Renderer) Release(b []byte) {
	buf := b[:0]
	r.pool.Put(&buf)
}

// Render renders rows as "1|2|3". The returned bytes are the caller's until it
// calls Release.
//
// Examples:
//
//	b := r.Render([]int{1, 2, 3})  => "1|2|3", valid until r.Release(b)
func (r *Renderer) Render(rows []int) []byte {
	p := r.pool.Get().(*[]byte)

	buf := (*p)[:0]
	for i, row := range rows {
		if i > 0 {
			buf = append(buf, '|')
		}
		buf = strconv.AppendInt(buf, int64(row), 10)
	}
	*p = buf

	// CHANGE CODE BELOW THIS LINE
	// The renderer is done with the buffer, so it goes back to the pool.
	r.pool.Put(p)

	return buf
	// CHANGE CODE ABOVE THIS LINE
}
