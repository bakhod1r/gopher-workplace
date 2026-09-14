// Package decoratelogger — Gopher Workplace challenge.
package decoratelogger

import "io"

// Counter wraps an io.Writer and records what passed through it.
//
// It writes everything to the wrapped writer unchanged; it only observes.
type Counter struct {
	W      io.Writer
	Bytes  int64 // total bytes reported written by the wrapped writer
	Writes int   // number of Write calls, successful or not
}

// Write implements io.Writer.
//
// It forwards p to the wrapped writer and returns exactly what that writer
// returned. Bytes counts what the wrapped writer says it wrote, so a short write
// counts short. Writes counts every call, including failed ones.
func (c *Counter) Write(p []byte) (int, error) {
	// TODO(candidate): forward, record, return the inner result unchanged.
	panic("not implemented")
}

// Prefixer wraps an io.Writer and prepends Prefix to every Write.
type Prefixer struct {
	W      io.Writer
	Prefix string
}

// Write implements io.Writer.
//
// It writes Prefix followed by p in one call to the wrapped writer, and reports
// how many bytes of p were written — never counting the prefix, and never more
// than len(p). An empty p is written through as-is.
//
// Examples:
//
//	Prefixer{W: buf, Prefix: "> "}.Write([]byte("hi"))  => 2, nil; buf holds "> hi"
func (p *Prefixer) Write(b []byte) (int, error) {
	// TODO(candidate): write prefix+b, then report only b's share.
	panic("not implemented")
}
