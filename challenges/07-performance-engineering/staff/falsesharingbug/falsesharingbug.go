// Package falsesharingbug — Gopher Workplace challenge.
package falsesharingbug

// cell is one worker's counter, padded out to a cache line so that two workers
// incrementing neighbouring counters do not fight over the same line.
type cell struct {
	n   uint64
	pad [7]uint64
}

// Counters is a set of per-worker tallies. Each worker owns exactly one cell
// and is the only writer to it, so no lock and no atomic is needed on the hot
// path; the totals are read only after the workers have stopped.
type Counters struct {
	cells []cell
}

// New builds counters for the given number of workers.
//
// Examples:
//
//	New(4).Total() => 0
func New(workers int) *Counters {
	return &Counters{cells: make([]cell, workers)}
}

// Add credits delta to the calling worker's own counter.
//
// Examples:
//
//	c := New(2); c.Add(0, 3); c.Add(1, 4); c.Total() => 7
//	c := New(2); c.Add(1, 5); c.PerWorker() => [0 5]
func (c *Counters) Add(worker int, delta uint64) {
	// CHANGE CODE BELOW THIS LINE
	c.cells[0].n += delta
	// CHANGE CODE ABOVE THIS LINE
}

// Total sums every worker's counter. Call it only once the workers are done.
//
// Examples:
//
//	c := New(3); c.Add(2, 9); c.Total() => 9
func (c *Counters) Total() uint64 {
	var total uint64
	for i := range c.cells {
		total += c.cells[i].n
	}
	return total
}

// PerWorker returns a copy of the individual counters, in worker order.
//
// Examples:
//
//	c := New(2); c.Add(0, 1); c.PerWorker() => [1 0]
func (c *Counters) PerWorker() []uint64 {
	out := make([]uint64, len(c.cells))
	for i := range c.cells {
		out[i] = c.cells[i].n
	}
	return out
}

// Reset zeroes every counter.
//
// Examples:
//
//	c := New(2); c.Add(0, 1); c.Reset(); c.Total() => 0
func (c *Counters) Reset() {
	clear(c.cells)
}
