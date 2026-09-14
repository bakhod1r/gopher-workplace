// Package decorateadaptermix — Gopher Workplace challenge.
package decorateadaptermix

import "io"

// Chunks is a source from another library: it hands out whole strings, one call
// at a time, and knows nothing about io.Reader. This is the situation an adapter
// exists for — the type is useful, the interface is wrong, and neither is yours
// to change.
type Chunks struct {
	Parts []string
	i     int
}

// NewChunks builds a source over the given parts.
func NewChunks(parts ...string) *Chunks {
	return &Chunks{Parts: parts}
}

// Next returns the next part and whether there was one.
//
// Examples:
//
//	c := NewChunks("ab", "cd")
//	c.Next()  => "ab", true
//	c.Next()  => "cd", true
//	c.Next()  => "", false
func (c *Chunks) Next() (string, bool) {
	if c.i >= len(c.Parts) {
		return "", false
	}
	part := c.Parts[c.i]
	c.i++
	return part, true
}

// chunkReader adapts a *Chunks to io.Reader. It holds whatever is left over from
// the last part, because a caller's buffer may be smaller than a part.
type chunkReader struct {
	src  *Chunks
	rest string
}

// AsReader adapts a *Chunks to an io.Reader, so everything in the standard
// library that reads bytes can read it.
//
// Examples:
//
//	io.ReadAll(AsReader(NewChunks("ab", "cd")))  => "abcd", nil
func AsReader(c *Chunks) io.Reader {
	return &chunkReader{src: c}
}

// Read implements io.Reader.
//
// The contract is the part that matters, and it is easy to get subtly wrong:
//   - fill p with as much as is available and return how many bytes were written;
//   - a part longer than p is returned across several calls, losing nothing;
//   - when the source is exhausted, return 0 and io.EOF — a reader that returns
//     (0, nil) forever is a reader that hangs its caller in a loop.
//
// Examples:
//
//	r := AsReader(NewChunks("hello"))
//	p := make([]byte, 2)
//	r.Read(p)  => 2, nil   // "he"
//	r.Read(p)  => 2, nil   // "ll"
//	r.Read(p)  => 1, nil   // "o"
//	r.Read(p)  => 0, io.EOF
func (r *chunkReader) Read(p []byte) (int, error) {
	// TODO(candidate): serve from the leftover, pulling parts as needed, and
	// report EOF when there is nothing left.
	panic("not implemented")
}

// readerFunc adapts a plain function to io.Reader — the same trick as
// http.HandlerFunc, and what lets a decorator be written as a closure instead of
// a struct.
type readerFunc func(p []byte) (int, error)

// Read implements io.Reader.
func (f readerFunc) Read(p []byte) (int, error) { return f(p) }

// CountingReader wraps r so that every byte read through it is added to *n. It
// is a decorator: same interface in, same interface out, and the wrapped reader
// never learns it is being measured.
//
// Examples:
//
//	var n int
//	io.ReadAll(CountingReader(AsReader(NewChunks("abcd")), &n))  => "abcd"
//	n  => 4
func CountingReader(r io.Reader, n *int) io.Reader {
	// TODO(candidate): wrap r so reads are counted.
	panic("not implemented")
}

// UpperReader wraps r so that ASCII lowercase letters come out uppercase.
// Everything else passes through untouched.
//
// Examples:
//
//	io.ReadAll(UpperReader(AsReader(NewChunks("ab-cd"))))  => "AB-CD"
func UpperReader(r io.Reader) io.Reader {
	// TODO(candidate): wrap r so the bytes it produces are uppercased.
	panic("not implemented")
}

// ReadString reads r to the end and returns what it produced.
//
// Examples:
//
//	ReadString(AsReader(NewChunks("ab", "cd")))  => "abcd", nil
func ReadString(r io.Reader) (string, error) {
	// TODO(candidate): drain the reader.
	panic("not implemented")
}
