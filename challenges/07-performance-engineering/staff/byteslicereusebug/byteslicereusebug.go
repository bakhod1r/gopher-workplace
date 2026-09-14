// Package byteslicereusebug — Gopher Workplace challenge.
package byteslicereusebug

import "bytes"

// Reader splits a newline-delimited payload into records. It decodes each
// record through one reusable scratch buffer so that scanning a large
// payload does not allocate per byte.
type Reader struct {
	src  []byte
	buf  []byte
	pos  int
	read int
}

// NewReader builds a reader over the payload. The payload is not copied.
//
// Examples:
//
//	NewReader([]byte("a\nb")).Records() => 0
func NewReader(src []byte) *Reader {
	return &Reader{src: src, buf: make([]byte, 0, 64)}
}

// Records reports how many records the reader has handed out.
func (r *Reader) Records() int { return r.read }

// Next returns the next record, or false when the payload is exhausted.
// Records handed out by Next stay valid for as long as the caller keeps
// them: later calls must not disturb earlier results.
//
// Examples:
//
//	r := NewReader([]byte("ab\ncd")); b, ok := r.Next() => "ab", true
//	r := NewReader([]byte("ab"));     b, ok := r.Next() => "ab", true
//	r := NewReader(nil);              b, ok := r.Next() => nil, false
func (r *Reader) Next() ([]byte, bool) {
	if r.pos >= len(r.src) {
		return nil, false
	}
	end := r.pos
	for end < len(r.src) && r.src[end] != '\n' {
		end++
	}
	// Decode through the scratch buffer: leading spaces are trimmed off.
	r.buf = append(r.buf[:0], bytes.TrimLeft(r.src[r.pos:end], " ")...)
	r.pos = end + 1
	r.read++
	// CHANGE CODE BELOW THIS LINE
	return r.buf, true
	// CHANGE CODE ABOVE THIS LINE
}

// ReadAll drains the payload into one slice of records.
//
// Examples:
//
//	ReadAll([]byte("a\nb\nc")) => ["a" "b" "c"]
func ReadAll(src []byte) [][]byte {
	r := NewReader(src)
	var out [][]byte
	for {
		rec, ok := r.Next()
		if !ok {
			return out
		}
		out = append(out, rec)
	}
}

// Distinct reports how many of the records in a payload are unique.
//
// Examples:
//
//	Distinct([]byte("a\nb\na")) => 2
func Distinct(src []byte) int {
	seen := make(map[string]struct{})
	for _, rec := range ReadAll(src) {
		seen[string(rec)] = struct{}{}
	}
	return len(seen)
}
