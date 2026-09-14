package atomicpaddingbug

import (
	"sync"
	"testing"
	"unsafe"
)

func TestShardCountRoundsToPowerOfTwo(t *testing.T) {
	if got := NewCounter(8).Shards(); got != 8 {
		t.Errorf("Shards(8) = %d, want 8", got)
	}
	if got := NewCounter(5).Shards(); got != 8 {
		t.Errorf("Shards(5) = %d, want 8", got)
	}
	if got := NewCounter(0).Shards(); got != 1 {
		t.Errorf("Shards(0) = %d, want 1", got)
	}
}

func TestShardIsOneCacheLineWide(t *testing.T) {
	if got := unsafe.Sizeof(shard{}); got != cacheLine {
		t.Errorf("sizeof(shard) = %d, want %d — shards must not share a cache line", got, cacheLine)
	}
}

func TestTotalCountsEveryEvent(t *testing.T) {
	c := NewCounter(8)
	for i := 0; i < 1000; i++ {
		c.Inc(uint64(i))
	}
	if got := c.Total(); got != 1000 {
		t.Errorf("Total = %d, want 1000", got)
	}
}

func TestShardIndexIsInRange(t *testing.T) {
	c := NewCounter(16)
	for i := 0; i < 1000; i++ {
		s := c.ShardOf(uint64(i))
		if s < 0 || s >= c.Shards() {
			t.Fatalf("ShardOf(%d) = %d, out of range [0,%d)", i, s, c.Shards())
		}
	}
}

func TestWritersAreSpreadAcrossShards(t *testing.T) {
	c := NewCounter(16)
	for i := 0; i < 100_000; i++ {
		c.Inc(uint64(i))
	}
	if got := c.Occupied(); got != 16 {
		t.Errorf("Occupied = %d of %d shards — every id is landing on one shard, so writers all contend on the same word", got, c.Shards())
	}
	for i := range c.shards {
		got := c.shards[i].n.Load()
		if got < 100_000/16/2 {
			t.Errorf("shard %d holds %d of 100000 events, want a roughly even share", i, got)
		}
	}
}

func TestConcurrentIncrementsAreExactAndSpread(t *testing.T) {
	const writers, each = 8, 20_000
	c := NewCounter(16)
	var wg sync.WaitGroup
	for w := 0; w < writers; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for i := 0; i < each; i++ {
				c.Inc(uint64(w*each + i))
			}
		}(w)
	}
	wg.Wait()
	if got := c.Total(); got != writers*each {
		t.Errorf("Total = %d, want %d — increments were lost", got, writers*each)
	}
	if got := c.Occupied(); got != 16 {
		t.Errorf("Occupied = %d of 16 — all %d writers serialised on a single shard", got, writers)
	}
}
