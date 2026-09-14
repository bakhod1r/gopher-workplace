// Package poolputaliasbug — Gopher Workplace challenge.
package poolputaliasbug

import (
	"strconv"
	"sync"
)

// Pool is a fixed free list of byte buffers shared by every encoder goroutine.
// Buffers are handed out by Get and returned by Put; a returned buffer is
// immediately available to the next caller.
type Pool struct {
	mu   sync.Mutex
	free [][]byte
}

// NewPool builds a pool primed with n buffers of the given capacity.
//
// Examples:
//
//	NewPool(2, 64).Idle() => 2
func NewPool(n, capacity int) *Pool {
	p := &Pool{}
	for i := 0; i < n; i++ {
		p.free = append(p.free, make([]byte, 0, capacity))
	}
	return p
}

// Idle reports how many buffers are currently sitting in the pool.
func (p *Pool) Idle() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.free)
}

// Get takes a buffer from the pool, or allocates one if the pool is empty.
// The returned buffer has length zero.
func (p *Pool) Get() []byte {
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.free) == 0 {
		return make([]byte, 0, 64)
	}
	b := p.free[len(p.free)-1]
	p.free = p.free[:len(p.free)-1]
	return b[:0]
}

// Put returns a buffer to the pool for the next caller to use.
func (p *Pool) Put(b []byte) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.free = append(p.free, b[:0])
}

// Render formats one record — the id, then each value, comma separated — into
// a pooled buffer and returns the finished record. The buffer goes back to the
// pool before Render returns, so the result must not depend on it any more.
//
// Examples:
//
//	Render(p, 7, []int{1, 2}) => "7:1,2"
//	Render(p, 0, nil)         => "0:"
//	Render(p, 12, []int{5})   => "12:5"
func Render(p *Pool, id int, vals []int) []byte {
	buf := p.Get()
	buf = strconv.AppendInt(buf, int64(id), 10)
	buf = append(buf, ':')
	for i, v := range vals {
		if i > 0 {
			buf = append(buf, ',')
		}
		buf = strconv.AppendInt(buf, int64(v), 10)
	}
	// CHANGE CODE BELOW THIS LINE
	out := buf
	// CHANGE CODE ABOVE THIS LINE
	p.Put(buf)
	return out
}

// RenderAll renders every record in ids against the same pool and collects the
// results. Every returned record must survive the rendering of the ones after
// it.
//
// Examples:
//
//	RenderAll(NewPool(1, 64), []int{1, 2}) => ["1:", "2:"]
func RenderAll(p *Pool, ids []int) [][]byte {
	out := make([][]byte, 0, len(ids))
	for _, id := range ids {
		out = append(out, Render(p, id, nil))
	}
	return out
}
