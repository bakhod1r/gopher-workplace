// Package atomicpaddingbug — Gopher Workplace challenge.
package atomicpaddingbug

import "sync/atomic"

// cacheLine is the padded width of one shard. Each shard sits on its own
// cache line so that writers hitting different shards do not invalidate each
// other's lines.
const cacheLine = 64

// shard is one counter, padded out to a full cache line.
type shard struct {
	n atomic.Int64
	_ [cacheLine - 8]byte
}

// Counter is a sharded event counter. Writers are spread across shards by
// id so that a hot ingest path does not serialise on one atomic word.
type Counter struct {
	shards []shard
	mask   uint64
}

// NewCounter builds a counter with n shards, rounded up to a power of two so
// the shard index is a mask instead of a division.
//
// Examples:
//
//	NewCounter(8).Shards()  => 8
//	NewCounter(5).Shards()  => 8
//	NewCounter(0).Shards()  => 1
func NewCounter(n int) *Counter {
	size := 1
	for size < n {
		size *= 2
	}
	// CHANGE CODE BELOW THIS LINE
	mask := uint64(size) & uint64(size-1)
	// CHANGE CODE ABOVE THIS LINE
	return &Counter{shards: make([]shard, size), mask: mask}
}

// Shards reports how many shards the counter holds.
func (c *Counter) Shards() int { return len(c.shards) }

// ShardOf reports which shard the given id is routed to.
//
// Examples:
//
//	NewCounter(8).ShardOf(0) < 8 => true
func (c *Counter) ShardOf(id uint64) int {
	h := id * 0x9E3779B97F4A7C15
	h ^= h >> 29
	return int(h & c.mask)
}

// Inc adds one event for the given id.
//
// Examples:
//
//	c := NewCounter(8); c.Inc(1); c.Total() => 1
func (c *Counter) Inc(id uint64) {
	c.shards[c.ShardOf(id)].n.Add(1)
}

// Total sums every shard.
//
// Examples:
//
//	c := NewCounter(4); c.Inc(1); c.Inc(2); c.Total() => 2
func (c *Counter) Total() int64 {
	var total int64
	for i := range c.shards {
		total += c.shards[i].n.Load()
	}
	return total
}

// Occupied reports how many shards have seen at least one event. A healthy
// sharded counter spreads a large id space across most of its shards.
//
// Examples:
//
//	c := NewCounter(4); c.Inc(1); c.Occupied() => 1
func (c *Counter) Occupied() int {
	used := 0
	for i := range c.shards {
		if c.shards[i].n.Load() > 0 {
			used++
		}
	}
	return used
}
