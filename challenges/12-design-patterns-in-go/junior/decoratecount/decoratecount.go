// Package decoratecount — Gopher Workplace challenge.
package decoratecount

import "io"

// CountingReader wraps an io.Reader and records what was read through it.
type CountingReader struct {
	R     io.Reader
	Bytes int64 // total bytes handed back by the wrapped reader
	Reads int   // number of Read calls, successful or not
}

// Read implements io.Reader.
//
// It forwards to the wrapped reader and returns its result unchanged — the byte
// count and the error, io.EOF included. Bytes accumulates what the wrapped reader
// actually returned; Reads counts every call.
func (c *CountingReader) Read(p []byte) (int, error) {
	// TODO(candidate): forward, record, return the inner result unchanged.
	panic("not implemented")
}

// LimitedReader wraps an io.Reader and stops after N bytes.
type LimitedReader struct {
	R io.Reader
	N int64 // bytes still allowed through; decremented as data is read
}

// Read implements io.Reader.
//
// Once the budget is exhausted it reports io.EOF without touching the wrapped
// reader. Otherwise it reads at most the remaining budget and decrements it by
// what came back.
//
// Examples:
//
//	r := &LimitedReader{R: strings.NewReader("hello"), N: 3}
//	io.ReadAll(r) => "hel", nil
func (l *LimitedReader) Read(p []byte) (int, error) {
	// TODO(candidate): enforce the budget, then forward.
	panic("not implemented")
}
