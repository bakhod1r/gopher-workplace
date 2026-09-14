// Package bufaliasbug — Gopher Workplace challenge.
package bufaliasbug

import "strconv"

// BufferPool is a deterministic free list of byte buffers.
type BufferPool struct {
	free [][]byte
}

// Get returns an empty buffer, recycled when one is available.
func (p *BufferPool) Get() []byte {
	if n := len(p.free); n > 0 {
		b := p.free[n-1]
		p.free = p.free[:n-1]
		return b[:0]
	}
	return make([]byte, 0, 64)
}

// Put returns a buffer to the pool.
func (p *BufferPool) Put(b []byte) { p.free = append(p.free, b) }

// Encode renders "id:value" into a pooled buffer and returns the encoded
// bytes. The returned slice belongs to the caller and must stay valid however
// many further Encode calls run against the same pool.
//
// Examples:
//
//	Encode(p, 1, "a") => []byte("1:a")
func Encode(p *BufferPool, id int, value string) []byte {
	b := p.Get()
	b = strconv.AppendInt(b, int64(id), 10)
	b = append(b, ':')
	b = append(b, value...)
	// CHANGE CODE BELOW THIS LINE
	out := b
	// CHANGE CODE ABOVE THIS LINE
	p.Put(b)
	return out
}

// EncodeAll encodes every record through the same pool.
//
// Examples:
//
//	EncodeAll(p, []int{1, 2}, []string{"a", "b"}) => [][]byte{[]byte("1:a"), []byte("2:b")}
func EncodeAll(p *BufferPool, ids []int, values []string) [][]byte {
	out := make([][]byte, 0, len(ids))
	for i := range ids {
		out = append(out, Encode(p, ids[i], values[i]))
	}
	return out
}
