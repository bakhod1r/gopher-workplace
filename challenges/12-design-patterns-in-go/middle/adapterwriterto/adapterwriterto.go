// Package adapterwriterto — Gopher Workplace challenge.
package adapterwriterto

import "io"

// Rows is the legacy result set: it yields one row at a time and reports false
// when the set is exhausted.
type Rows interface {
	Next() (row string, ok bool)
}

// SliceRows is a Rows over a fixed list.
type SliceRows struct {
	Data []string
	i    int
}

// Next implements Rows.
func (s *SliceRows) Next() (string, bool) {
	if s.i >= len(s.Data) {
		return "", false
	}
	s.i++
	return s.Data[s.i-1], true
}

// Dump adapts a Rows to io.WriterTo, rendering one row per line.
type Dump struct {
	R Rows
}

// WriteTo implements io.WriterTo.
//
// It writes every remaining row followed by "\n", and reports the total number of
// bytes written together with the first write error. On a short write it reports
// what actually landed and io.ErrShortWrite. A nil Rows writes nothing.
//
// Examples:
//
//	Dump{R: &SliceRows{Data: []string{"a", "bb"}}}.WriteTo(buf)
//	  => 5, nil; buf holds "a\nbb\n"
func (d Dump) WriteTo(w io.Writer) (int64, error) {
	// TODO(candidate): pull rows, write them, account for every byte.
	panic("not implemented")
}

// Reader adapts a Rows to io.Reader by way of WriteTo.
//
// It is a thin convenience: the whole result set is rendered on first use, then
// served from memory.
type Reader struct {
	D    Dump
	buf  []byte
	done bool
}

// Read implements io.Reader.
func (r *Reader) Read(p []byte) (int, error) {
	// TODO(candidate): render once via WriteTo, then serve from buf.
	panic("not implemented")
}
