// Package scratchsharebug — Gopher Workplace challenge.
package scratchsharebug

import "strconv"

// Renderer turns ids into fixed-shape labels. It is documented as safe for
// concurrent use: several goroutines share one Renderer.
type Renderer struct {
	prefix  string
	scratch []byte
}

// NewRenderer returns a Renderer emitting labels of the form "<prefix>-<id>".
func NewRenderer(prefix string) *Renderer {
	return &Renderer{prefix: prefix, scratch: make([]byte, 0, 32)}
}

// Label renders one id. It is safe to call from several goroutines at once;
// each call's result depends only on its own argument.
//
// Examples:
//
//	NewRenderer("req").Label(7) => "req-7"
func (r *Renderer) Label(id int) string {
	// CHANGE CODE BELOW THIS LINE
	buf := r.scratch[:0]
	// CHANGE CODE ABOVE THIS LINE
	buf = append(buf, r.prefix...)
	buf = append(buf, '-')
	buf = strconv.AppendInt(buf, int64(id), 10)
	return string(buf)
}
