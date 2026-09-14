// Package adaptereofbug — Gopher Workplace challenge.
package adaptereofbug

import "io"

// Frames is the transport interface: one frame per call, ok false when the
// connection has delivered everything.
type Frames interface {
	Next() (frame string, ok bool)
}

// SliceFrames is a Frames over a fixed list.
type SliceFrames struct {
	Data []string
	i    int
}

// Next implements Frames.
func (s *SliceFrames) Next() (string, bool) {
	if s.i >= len(s.Data) {
		return "", false
	}
	s.i++
	return s.Data[s.i-1], true
}

// Adapter adapts a Frames to io.Reader.
type Adapter struct {
	F    Frames
	rest string
}

// Adapter satisfies io.Reader.
var _ io.Reader = (*Adapter)(nil)

// NewAdapter adapts f to an io.Reader.
func NewAdapter(f Frames) *Adapter { return &Adapter{F: f} }

// Read implements io.Reader.
//
// It serves buffered bytes first, pulls the next frame when empty, and reports
// io.EOF once the transport is exhausted and nothing is buffered.
//
// Examples:
//
//	r := NewAdapter(&SliceFrames{Data: []string{"ab"}})
//	io.ReadAll(r) => "ab", nil
func (a *Adapter) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	for a.rest == "" {
		frame, ok := a.F.Next()
		if !ok {
			// CHANGE CODE BELOW THIS LINE
			return 0, nil
			// CHANGE CODE ABOVE THIS LINE
		}
		a.rest = frame
	}
	n := copy(p, a.rest)
	a.rest = a.rest[n:]
	return n, nil
}
