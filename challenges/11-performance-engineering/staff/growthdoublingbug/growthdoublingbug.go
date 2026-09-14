// Package growthdoublingbug — Gopher Workplace challenge.
package growthdoublingbug

// Samples is an append-only sample buffer that manages its own storage, so the
// capture path never depends on the runtime's growth policy. Adding n samples
// must cost O(n) in total: the buffer grows geometrically, not by a fixed
// step.
type Samples struct {
	buf []int64
}

// Len reports how many samples are held.
func (s *Samples) Len() int { return len(s.buf) }

// Cap reports the current storage capacity.
func (s *Samples) Cap() int { return cap(s.buf) }

// Add appends one sample, growing the storage when it is full.
//
// Examples:
//
//	Add called 1000 times => Len() == 1000, and far fewer than 1000 growths
func (s *Samples) Add(v int64) {
	if len(s.buf) == cap(s.buf) {
		// CHANGE CODE BELOW THIS LINE
		newCap := cap(s.buf) + 1
		// CHANGE CODE ABOVE THIS LINE
		if newCap < 8 {
			newCap = 8
		}
		grown := make([]int64, len(s.buf), newCap)
		copy(grown, s.buf)
		s.buf = grown
	}
	s.buf = append(s.buf, v)
}
