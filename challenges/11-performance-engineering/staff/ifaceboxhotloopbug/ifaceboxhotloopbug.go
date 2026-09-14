// Package ifaceboxhotloopbug — Gopher Workplace challenge.
package ifaceboxhotloopbug

// Aggregator accumulates integer observations from a hot ingest loop.
//
// It keeps a generic fallback path (fallback) for callers that hand it values
// of types it does not know statically, and a typed path for the common case
// of a plain int.
type Aggregator struct {
	sum   int64
	count int64
	max   int64
	// fallback is the untyped path: it type-switches and forwards to addInt.
	fallback func(any)
}

// NewAggregator builds an empty aggregator.
//
// Examples:
//
//	NewAggregator().Count() => 0
//	NewAggregator().Sum()   => 0
func NewAggregator() *Aggregator {
	a := &Aggregator{}
	a.fallback = func(v any) {
		switch n := v.(type) {
		case int:
			a.addInt(int64(n))
		case int64:
			a.addInt(n)
		}
	}
	return a
}

// Add records one observation from the hot loop.
//
// Examples:
//
//	a := NewAggregator(); a.Add(4000); a.Sum()   => 4000
//	a := NewAggregator(); a.Add(4000); a.Count() => 1
//	a := NewAggregator(); a.Add(1); a.Add(9); a.Max() => 9
func (a *Aggregator) Add(v int) {
	// CHANGE CODE BELOW THIS LINE
	a.fallback(v)
	// CHANGE CODE ABOVE THIS LINE
}

// AddAll records every value in vs, in order.
//
// Examples:
//
//	a := NewAggregator(); a.AddAll([]int{1, 2, 3}); a.Sum() => 6
func (a *Aggregator) AddAll(vs []int) {
	for _, v := range vs {
		a.Add(v)
	}
}

// addInt is the typed accumulation path shared by both doors.
func (a *Aggregator) addInt(n int64) {
	a.sum += n
	a.count++
	if a.count == 1 || n > a.max {
		a.max = n
	}
}

// Sum reports the total of every observation.
func (a *Aggregator) Sum() int64 { return a.sum }

// Count reports how many observations were recorded.
func (a *Aggregator) Count() int64 { return a.count }

// Max reports the largest observation, or 0 when there were none.
func (a *Aggregator) Max() int64 { return a.max }
