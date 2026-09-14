// Package poolnoresetbug — Gopher Workplace challenge.
package poolnoresetbug

// BufferPool is a deterministic free list of byte buffers: no background
// scavenging, no per-P caches, so its behaviour is exactly reproducible.
type BufferPool struct {
	free [][]byte
}

// Get hands out a buffer that is ready to be appended to — length zero,
// whatever capacity the recycled buffer already had.
//
// Examples:
//
//	(&BufferPool{}).Get() => []byte{} with cap 64
func (p *BufferPool) Get() []byte {
	if n := len(p.free); n > 0 {
		b := p.free[n-1]
		p.free = p.free[:n-1]
		// CHANGE CODE BELOW THIS LINE
		return b
		// CHANGE CODE ABOVE THIS LINE
	}
	return make([]byte, 0, 64)
}

// Put returns a buffer to the pool.
func (p *BufferPool) Put(b []byte) { p.free = append(p.free, b) }

// Render formats one "name=value" pair using a pooled buffer.
//
// Examples:
//
//	Render(p, "a", "1") => "a=1"
func Render(p *BufferPool, name, value string) string {
	b := p.Get()
	b = append(b, name...)
	b = append(b, '=')
	b = append(b, value...)
	s := string(b)
	p.Put(b)
	return s
}

// RenderAll formats every pair through the same pool.
//
// Examples:
//
//	RenderAll(p, []string{"a", "b"}, []string{"1", "2"}) => []string{"a=1", "b=2"}
func RenderAll(p *BufferPool, names, values []string) []string {
	out := make([]string, 0, len(names))
	for i := range names {
		out = append(out, Render(p, names[i], values[i]))
	}
	return out
}
