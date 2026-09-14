// Package metricfanin — Gopher Workplace challenge.
package metricfanin

import (
	"sort"
	"sync"
)

// MergeShardStats fans several per-shard metric producers into one merged
// stream and returns every rendered sample, sorted so the report does not
// depend on which shard replied first.
//
// Examples:
//
//	MergeShardStats({"a": [1 2]}, render)          => ["a=1" "a=2"]
//	MergeShardStats({"a": [1], "b": [2]}, render)  => ["a=1" "b=2"]
//	MergeShardStats(nil, render)                   => []
func MergeShardStats(shards map[string][]int, render func(shard string, value int) string) []string {
	out := []string{}
	if len(shards) == 0 {
		return out
	}

	merged := make(chan string)

	var wg sync.WaitGroup
	for shard, values := range shards {
		wg.Add(1)
		go func(shard string, values []int) {
			defer wg.Done()
			for _, v := range values {
				merged <- render(shard, v)
			}
		}(shard, values)
	}

	go func() {
		wg.Wait()
		close(merged)
	}()

	// CHANGE CODE BELOW THIS LINE
	for range shards {
		out = append(out, <-merged)
	}
	// CHANGE CODE ABOVE THIS LINE

	sort.Strings(out)
	return out
}
