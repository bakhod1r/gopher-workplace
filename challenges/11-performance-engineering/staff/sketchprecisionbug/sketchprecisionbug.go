// Package sketchprecisionbug — Gopher Workplace challenge.
package sketchprecisionbug

import (
	"errors"
	"hash/fnv"
)

// depth is the number of independent hash rows in the sketch.
const depth = 4

// ErrWidth reports a merge between sketches of different widths.
var ErrWidth = errors.New("sketch width mismatch")

// Sketch is a count-min sketch over symbol names: fixed memory regardless of
// how many distinct symbols it sees. Its contract is one-sided — an estimate
// may be too high, never too low.
type Sketch struct {
	width int
	table [][]uint32
}

// New returns an empty sketch of the given width.
func New(width int) *Sketch {
	s := &Sketch{width: width, table: make([][]uint32, depth)}
	for i := range s.table {
		s.table[i] = make([]uint32, width)
	}
	return s
}

// Cells reports how many counters the sketch occupies. It is fixed at
// construction: neither adding keys nor merging may grow it.
func (s *Sketch) Cells() int { return depth * s.width }

func (s *Sketch) column(row int, key string) int {
	h := fnv.New32a()
	h.Write([]byte{byte(row), 0x9e})
	h.Write([]byte(key))
	return int(h.Sum32() % uint32(s.width))
}

// Add charges n observations of key to the sketch.
func (s *Sketch) Add(key string, n uint32) {
	for i := 0; i < depth; i++ {
		s.table[i][s.column(i, key)] += n
	}
}

// Estimate reports the sketch's upper bound on how many observations of key it
// has seen.
func (s *Sketch) Estimate(key string) uint32 {
	est := ^uint32(0)
	for i := 0; i < depth; i++ {
		if v := s.table[i][s.column(i, key)]; v < est {
			est = v
		}
	}
	return est
}

// Merge folds another sketch of the same width into s. The merged sketch must
// answer as though every observation counted by either sketch had been added
// to it directly, so the no-underestimate contract survives the merge.
//
// Examples:
//
//	a.Add("x", 5); b.Add("x", 5); a.Merge(b); a.Estimate("x") => 10
func (s *Sketch) Merge(o *Sketch) error {
	if s.width != o.width {
		return ErrWidth
	}
	for i := 0; i < depth; i++ {
		for j := 0; j < s.width; j++ {
			// CHANGE CODE BELOW THIS LINE
			s.table[i][j] = max(s.table[i][j], o.table[i][j])
			// CHANGE CODE ABOVE THIS LINE
		}
	}
	return nil
}
