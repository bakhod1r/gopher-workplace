// Package shardstats — Gopher Workplace challenge.
package shardstats

import "sync/atomic"

// CacheLine is the cache line size the ingest fleet is tuned for. Two counters
// that share a line are written by two cores through the same line, and every
// increment invalidates the other core's copy.
const CacheLine = 64

// shard is one per-core ingest counter.
type shard struct {
	// CHANGE CODE BELOW THIS LINE
	events atomic.Int64
	// CHANGE CODE ABOVE THIS LINE
}

// Stats tallies ingested events with one counter per shard, so the hot path
// never contends on a single word. Shard index is chosen by the caller, which
// uses its worker ID.
type Stats struct {
	shards []shard
}

// NewStats returns stats with n shards. An n of zero or less means one shard.
func NewStats(n int) *Stats {
	if n < 1 {
		n = 1
	}
	return &Stats{shards: make([]shard, n)}
}

// Record adds one event to the given shard.
//
// Examples:
//
//	NewStats(4); Record(0); Total()  => 1
func (s *Stats) Record(shardIndex int) {
	s.shards[shardIndex%len(s.shards)].events.Add(1)
}

// Shard returns the tally for one shard.
func (s *Stats) Shard(shardIndex int) int64 {
	return s.shards[shardIndex%len(s.shards)].events.Load()
}

// Total returns the sum of every shard.
func (s *Stats) Total() int64 {
	var total int64
	for i := range s.shards {
		total += s.shards[i].events.Load()
	}
	return total
}
