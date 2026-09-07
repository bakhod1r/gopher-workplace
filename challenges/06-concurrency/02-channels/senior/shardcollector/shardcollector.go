// Package shardcollector — Gopher Workplace challenge.
package shardcollector

import (
	"sort"
	"sync"
)

// CollectShards fans in the row counts reported by every database shard and
// returns them sorted ascending. Each shard reports on its own channel and the
// shards finish at different times, so the counts are merged through one
// results channel closed after the last shard is done.
//
// Examples:
//
//	shards [3],[1,2]   => [1 2 3]
//	shards [5]         => [5]
//	shards (none)      => nil
func CollectShards(shards []<-chan int) []int {
	results := make(chan int)

	var wg sync.WaitGroup
	for _, shard := range shards {
		wg.Add(1)
		go func(shard <-chan int) {
			defer wg.Done()
			for count := range shard {
				results <- count
			}
			// CHANGE CODE BELOW THIS LINE
			close(results)
			// CHANGE CODE ABOVE THIS LINE
		}(shard)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	var counts []int
	for c := range results {
		counts = append(counts, c)
	}
	sort.Ints(counts)

	return counts
}
