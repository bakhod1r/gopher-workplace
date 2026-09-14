// Package adapteralloccopybug — Gopher Workplace challenge.
package adapteralloccopybug

import "io"

// Blocks is the legacy transport: it hands out one block at a time, and the block
// it returns stays valid until the next call.
type Blocks interface {
	Next() (block []byte, ok bool)
}

// SliceBlocks is a Blocks over a fixed list.
type SliceBlocks struct {
	Data [][]byte
	i    int
}

// Next implements Blocks.
func (s *SliceBlocks) Next() ([]byte, bool) {
	if s.i >= len(s.Data) {
		return nil, false
	}
	s.i++
	return s.Data[s.i-1], true
}

// Adapter adapts a Blocks to io.Reader.
//
// Read is on the ingest path and is called once per buffer-full, so its
// allocation cost must be flat: it must not allocate in proportion to the data
// it moves.
type Adapter struct {
	B    Blocks
	rest []byte
	done bool
}

// NewAdapter adapts b to an io.Reader.
func NewAdapter(b Blocks) *Adapter { return &Adapter{B: b} }

// Read implements io.Reader.
//
// It serves buffered bytes first, pulls the next block when empty, and reports
// io.EOF once the transport is exhausted and nothing is buffered.
//
// Examples:
//
//	r := NewAdapter(&SliceBlocks{Data: [][]byte{[]byte("ab")}})
//	io.ReadAll(r) => "ab", nil
func (a *Adapter) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	for len(a.rest) == 0 {
		if a.done {
			return 0, io.EOF
		}
		block, ok := a.B.Next()
		if !ok {
			a.done = true
			return 0, io.EOF
		}
		// CHANGE CODE BELOW THIS LINE
		buf := make([]byte, len(block))
		copy(buf, block)
		a.rest = buf
		// CHANGE CODE ABOVE THIS LINE
	}
	n := copy(p, a.rest)
	a.rest = a.rest[n:]
	return n, nil
}
