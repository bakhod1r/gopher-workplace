// Package chunkedcopybug — Gopher Workplace challenge.
package chunkedcopybug

// DefaultChunk is the transfer size the pipeline uses when none is given.
const DefaultChunk = 512

// Copier moves a payload into a destination buffer one chunk at a time and
// accounts for every byte it touches, so the cost of a transfer can be
// checked against the size of the payload.
type Copier struct {
	copied int
	chunks int
}

// NewCopier builds a copier with empty counters.
//
// Examples:
//
//	NewCopier().Copied() => 0
func NewCopier() *Copier { return &Copier{} }

// Copied reports how many bytes the copier has moved in total. A chunked
// transfer of n bytes moves n bytes; anything more is repeated work.
func (c *Copier) Copied() int { return c.copied }

// Chunks reports how many chunk transfers the copier has performed.
func (c *Copier) Chunks() int { return c.chunks }

// Copy moves src into dst chunk bytes at a time and returns the number of
// bytes placed in dst.
//
// Examples:
//
//	NewCopier().Copy(make([]byte, 4), []byte("abcd"), 2) => 4
//	NewCopier().Copy(make([]byte, 4), []byte("abcd"), 9) => 4
//	NewCopier().Copy(nil, nil, 8)                        => 0
func (c *Copier) Copy(dst, src []byte, chunk int) int {
	if chunk < 1 {
		chunk = DefaultChunk
	}
	placed := 0
	for off := 0; off < len(src); off += chunk {
		end := min(off+chunk, len(src))
		c.chunks++
		// CHANGE CODE BELOW THIS LINE
		n := copy(dst[off:], src[0:end])
		// CHANGE CODE ABOVE THIS LINE
		c.copied += n
		placed += n
	}
	return placed
}

// CopyAll copies src into a fresh buffer using the default chunk size and
// returns the buffer along with the copier that did the work.
//
// Examples:
//
//	b, _ := CopyAll([]byte("hello")); string(b) => "hello"
func CopyAll(src []byte) ([]byte, *Copier) {
	dst := make([]byte, len(src))
	c := NewCopier()
	c.Copy(dst, src, DefaultChunk)
	return dst, c
}
