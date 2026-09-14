// Package adapterbufferbug — Gopher Workplace challenge.
package adapterbufferbug

import "strings"

// Encoder is the legacy codec: it renders a record into a caller-supplied buffer
// and reports how many bytes it wrote.
type Encoder interface {
	Encode(dst []byte, record string) int
}

// UpperEncoder writes the upper-cased record into dst.
type UpperEncoder struct{}

// Encode implements Encoder.
func (UpperEncoder) Encode(dst []byte, record string) int {
	n := copy(dst, strings.ToUpper(record))
	return n
}

// Adapter adapts an Encoder to a simple string-in, string-out API.
//
// One Adapter is shared by every request handler in the process, so Render is
// called concurrently and must be safe for that.
type Adapter struct {
	E Encoder

	// CHANGE CODE BELOW THIS LINE

	// buf is reused across calls to keep Render allocation-free.
	buf [256]byte
}

// Render encodes record and returns the result.
//
// Records longer than the scratch buffer are truncated to its size.
//
// Examples:
//
//	(&Adapter{E: UpperEncoder{}}).Render("hi") => "HI"
func (a *Adapter) Render(record string) string {
	n := a.E.Encode(a.buf[:], record)
	return string(a.buf[:n])

	// CHANGE CODE ABOVE THIS LINE
}
