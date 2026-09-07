// Package refrelease — Gopher Workplace challenge.
package refrelease

import "sync/atomic"

// Buffer is a pooled network buffer shared by the reader, the parser and the
// writer. The last holder to let go returns it to the pool — exactly once.
// Returning it twice puts the same buffer in the pool under two owners, and the
// corruption surfaces later as one request reading another's bytes.
type Buffer struct {
	refs    atomic.Int64
	recycle func()
}

// NewBuffer returns a buffer held once, recycling itself with recycle when the
// last holder releases it.
func NewBuffer(recycle func()) *Buffer {
	b := &Buffer{recycle: recycle}
	b.refs.Store(1)
	return b
}

// Retain records another holder.
func (b *Buffer) Retain() { b.refs.Add(1) }

// Refs reports the current holder count.
func (b *Buffer) Refs() int64 { return b.refs.Load() }

// Release drops one holder, recycling the buffer when the last one lets go.
//
// Examples:
//
//	b := NewBuffer(recycle); b.Retain(); b.Release(); b.Release()  => recycled once
func (b *Buffer) Release() {
	// CHANGE CODE BELOW THIS LINE
	b.refs.Add(-1)

	if b.refs.Load() == 0 {
		b.recycle()
	}
	// CHANGE CODE ABOVE THIS LINE
}
