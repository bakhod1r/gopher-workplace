// Package poolcapleakbug — Gopher Workplace challenge.
package poolcapleakbug

import "sync"

// Batch is a pooled record batch. Its rows point at payloads that can be
// megabytes each.
type Batch struct {
	rows [][]byte
}

// Add appends one row.
func (b *Batch) Add(row []byte) { b.rows = append(b.rows, row) }

// Len reports how many rows the batch holds.
func (b *Batch) Len() int { return len(b.rows) }

// Retained reports how many payload references the batch's storage still
// holds, including slots past its length. A reset batch must retain none: a
// reference in an unused slot keeps that payload alive for as long as the
// batch sits in the pool.
func (b *Batch) Retained() int {
	full := b.rows[:cap(b.rows)]
	n := 0
	for _, r := range full {
		if r != nil {
			n++
		}
	}
	return n
}

// Reset empties the batch for reuse, keeping its row storage but releasing
// every payload it referenced.
func (b *Batch) Reset() {
	// CHANGE CODE BELOW THIS LINE
	b.rows = b.rows[:0]
	// CHANGE CODE ABOVE THIS LINE
}

// Pool recycles batches.
type Pool struct{ pool sync.Pool }

// NewPool returns a ready Pool.
func NewPool() *Pool {
	p := &Pool{}
	p.pool.New = func() any { return &Batch{} }
	return p
}

// Get returns an empty batch.
func (p *Pool) Get() *Batch { return p.pool.Get().(*Batch) }

// Put resets a batch and returns it to the pool.
func (p *Pool) Put(b *Batch) {
	b.Reset()
	p.pool.Put(b)
}
