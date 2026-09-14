// Package ratecounterwrapbug — Gopher Workplace challenge.
package ratecounterwrapbug

// Counter tracks a monotonically increasing 32-bit hardware counter that the
// NIC exposes, and reports the number of events that happened between reads.
// The hardware register is 32 bits wide, so on a busy link it wraps past
// 2^32 several times a day; the delta has to survive that.
type Counter struct {
	last  uint32
	total uint64
}

// NewCounter starts tracking from the given initial reading.
//
// Examples:
//
//	NewCounter(100).Total() => 0
func NewCounter(initial uint32) *Counter {
	return &Counter{last: initial}
}

// Delta records a new reading and returns how many events occurred since the
// previous one, accounting for the register wrapping past 2^32.
//
// Examples:
//
//	c := NewCounter(100); c.Delta(150)               => 50
//	c := NewCounter(0xFFFFFFF0); c.Delta(0x0000000F) => 31
//	c := NewCounter(0); c.Delta(0)                   => 0
func (c *Counter) Delta(now uint32) uint64 {
	// CHANGE CODE BELOW THIS LINE
	d := uint64(int64(now) - int64(c.last))
	// CHANGE CODE ABOVE THIS LINE
	c.last = now
	c.total += d
	return d
}

// Total returns the sum of every delta observed so far.
//
// Examples:
//
//	c := NewCounter(0); c.Delta(10); c.Delta(30); c.Total() => 30
func (c *Counter) Total() uint64 { return c.total }

// Rate returns events per second given the delta and the interval in seconds.
//
// Examples:
//
//	c := NewCounter(0); c.Rate(200, 4) => 50
func (c *Counter) Rate(now uint32, seconds uint64) uint64 {
	if seconds == 0 {
		return 0
	}
	return c.Delta(now) / seconds
}
