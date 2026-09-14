// Package decoratecopybug — Gopher Workplace challenge.
package decoratecopybug

import (
	"io"
	"strings"
)

// Redactor decorates a writer, replacing every occurrence of Secret with "***"
// before the bytes reach the wrapped writer.
//
// Secret never spans a Write call: callers hand over whole records. An empty
// Secret redacts nothing.
//
// Redactor.Write is on the shipping path and handles buffers of tens of kilobytes.
// Its allocation count must be flat — independent of the buffer size — and it must
// allocate nothing at all when the payload contains no secret, which is the common
// case.
type Redactor struct {
	W      io.Writer
	Secret string
	Hits   int // number of Write calls that contained the secret
}

// Write implements io.Writer.
//
// It reports len(p) on success, since the redacted form has a different length
// than the caller's bytes and the caller may only account for what it supplied.
func (r *Redactor) Write(p []byte) (int, error) {
	// CHANGE CODE BELOW THIS LINE
	clean := strings.ReplaceAll(string(p), r.Secret, "***")
	if clean != string(p) {
		r.Hits++
	}
	if _, err := io.WriteString(r.W, clean); err != nil {
		return 0, err
	}
	return len(p), nil
	// CHANGE CODE ABOVE THIS LINE
}
