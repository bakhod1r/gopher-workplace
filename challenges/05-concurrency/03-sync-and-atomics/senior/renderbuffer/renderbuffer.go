// Package renderbuffer — Gopher Workplace challenge.
package renderbuffer

import (
	"bytes"
	"sync"
)

// Renderer turns invoice rows into a plain-text document. Rendering happens on
// every request, so the scratch buffers are recycled through a sync.Pool
// instead of being allocated per call.
type Renderer struct {
	pool sync.Pool
}

// NewRenderer returns a renderer with an empty buffer pool.
func NewRenderer() *Renderer {
	return &Renderer{
		pool: sync.Pool{
			New: func() any { return new(bytes.Buffer) },
		},
	}
}

// Render writes one line per row and returns the document. The buffer is
// borrowed from the pool and returned to it, so a document must never contain
// anything from the request that borrowed the buffer before.
//
// Examples:
//
//	r.Render([]string{"a"})       => "a\n"
//	r.Render([]string{"a", "b"})  => "a\nb\n"
//	r.Render(nil)                 => ""
func (r *Renderer) Render(rows []string) string {
	buf := r.pool.Get().(*bytes.Buffer)
	// CHANGE CODE BELOW THIS LINE
	_ = buf.Len()
	// CHANGE CODE ABOVE THIS LINE
	for _, row := range rows {
		buf.WriteString(row)
		buf.WriteByte('\n')
	}
	out := buf.String()
	r.pool.Put(buf)
	return out
}
