// Package sketchprecisionbug — Gopher Workplace challenge.
package sketchprecisionbug

import (
	"math"
	"sort"
)

// Latency values the sketch covers, in seconds. The service records
// everything from sub-millisecond cache hits to multi-minute batch jobs, so
// the buckets have to span six orders of magnitude.
const (
	MinValue = 1e-3
	MaxValue = 1e3
)

// Sketch buckets latencies so that every value is representable within a
// fixed *relative* error. Relative accuracy across a wide range is what makes
// the bucket count small: each bucket has to be wider than the one below it in
// proportion to where it sits, not by a constant amount.
type Sketch struct {
	alpha  float64
	gamma  float64
	step   float64
	bounds []float64
	counts []int
}

// New builds a sketch guaranteeing relative error alpha over
// [MinValue, MaxValue].
//
// Examples:
//
//	New(0.01).Alpha() => 0.01
func New(alpha float64) *Sketch {
	s := &Sketch{
		alpha: alpha,
		gamma: (1 + alpha) / (1 - alpha),
		step:  2 * alpha,
	}
	lo := MinValue
	s.bounds = append(s.bounds, lo)
	for lo < MaxValue {
		lo = s.next(lo)
		s.bounds = append(s.bounds, lo)
	}
	s.counts = make([]int, len(s.bounds))
	return s
}

// next returns the upper bound of the bucket whose lower bound is lo.
func (s *Sketch) next(lo float64) float64 {
	// CHANGE CODE BELOW THIS LINE
	return lo + s.step
	// CHANGE CODE ABOVE THIS LINE
}

// Alpha returns the relative-error target.
func (s *Sketch) Alpha() float64 { return s.alpha }

// Buckets reports how many buckets the sketch needs to cover the range.
//
// Examples:
//
//	New(0.01).Buckets() < 1000 => true
func (s *Sketch) Buckets() int { return len(s.bounds) }

// Round returns the value the sketch would report for v: the representative
// of v's bucket.
//
// Examples:
//
//	New(0.01).Round(1)    => about 1
//	New(0.01).Round(500)  => about 500
//	New(0.01).Round(0.005) => about 0.005
func (s *Sketch) Round(v float64) float64 {
	if v <= MinValue || v > s.bounds[len(s.bounds)-1] {
		return v
	}
	i := sort.SearchFloat64s(s.bounds, v)
	if i == 0 {
		return s.bounds[0]
	}
	return (s.bounds[i-1] + s.bounds[i]) / 2
}

// RelativeError returns how far the sketch's reported value for v is from v,
// as a fraction of the reported value.
//
// Examples:
//
//	New(0.01).RelativeError(500) <= 0.01 => true
func (s *Sketch) RelativeError(v float64) float64 {
	r := s.Round(v)
	if r == 0 {
		return 0
	}
	return math.Abs(v-r) / r
}

// Add records an observation.
func (s *Sketch) Add(v float64) {
	if v <= MinValue {
		s.counts[0]++
		return
	}
	i := sort.SearchFloat64s(s.bounds, v)
	i = min(i, len(s.counts)-1)
	s.counts[i]++
}

// Count returns how many observations have been recorded.
func (s *Sketch) Count() int {
	n := 0
	for _, c := range s.counts {
		n += c
	}
	return n
}
