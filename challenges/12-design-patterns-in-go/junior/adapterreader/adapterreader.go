// Package adapterreader — Gopher Workplace challenge.
package adapterreader

// Source is the legacy interface the storage layer exposes. It hands out one
// whole chunk at a time and reports false when there are no chunks left.
type Source interface {
	Next() (chunk string, ok bool)
}

// Chunks is a Source over a fixed list.
type Chunks struct {
	Data []string
	i    int
}

// Next implements Source.
func (c *Chunks) Next() (string, bool) {
	if c.i >= len(c.Data) {
		return "", false
	}
	c.i++
	return c.Data[c.i-1], true
}

// ReaderAdapter adapts a Source to io.Reader.
//
// It pulls chunks as the caller needs bytes, keeping whatever did not fit in the
// caller's buffer for the next Read.
type ReaderAdapter struct {
	S    Source
	rest string // bytes pulled from S but not yet handed to the caller
	done bool   // S reported it has no more chunks
}

// NewReader adapts s to an io.Reader.
func NewReader(s Source) *ReaderAdapter {
	// TODO(candidate): return the adapter.
	panic("not implemented")
}

// Read implements io.Reader.
//
// It copies as much as fits from the buffered chunk, pulling the next chunk when
// the buffer runs dry. When the source is exhausted and nothing is buffered it
// reports io.EOF. Empty chunks from the source are skipped, not reported as EOF.
// A zero-length p reads nothing and reports no error.
//
// Examples:
//
//	r := NewReader(&Chunks{Data: []string{"ab", "cd"}})
//	io.ReadAll(r) => "abcd", nil
func (r *ReaderAdapter) Read(p []byte) (int, error) {
	// TODO(candidate): serve from rest, refill from the source, then EOF.
	panic("not implemented")
}
