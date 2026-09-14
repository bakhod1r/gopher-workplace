// Package shardaggregate — Gopher Workplace challenge.
package shardaggregate

import "sync"

// Count returns how many rows one shard holds for the given key space.
type Count func(shard int) map[string]int

// Aggregate fans the row-count query out over every shard and merges the
// per-shard maps into one total. The merge is where the workers meet: each of
// them publishes into the shared map, so the write has to carry the
// happens-before edge the other workers — and the caller — depend on.
//
// Examples:
//
//	Aggregate(2, 4, count) => merged totals over shards 0 and 1
//	Aggregate(0, 4, count) => an empty map
//	Aggregate(8, 1, count) => the same totals, one worker at a time
func Aggregate(shards, workers int, count Count) map[string]int {
	total := make(map[string]int)
	if shards <= 0 {
		return total
	}
	if workers < 1 {
		workers = 1
	}

	queue := make(chan int, shards)
	for shard := 0; shard < shards; shard++ {
		queue <- shard
	}
	close(queue)

	var mu sync.Mutex
	var wg sync.WaitGroup

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for shard := range queue {
				// CHANGE CODE BELOW THIS LINE
				mu.Lock()
				part := count(shard)
				mu.Unlock()

				for key, n := range part {
					total[key] += n
				}
				// CHANGE CODE ABOVE THIS LINE
			}
		}()
	}
	wg.Wait()

	return total
}
