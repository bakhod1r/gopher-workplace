// Package shardfaninclose — Gopher Workplace challenge.
package shardfaninclose

import (
	"sort"
	"sync"
)

// CollectSamples fans a set of shard readers into one merged channel and
// returns every sample they produced, sorted.
//
// Two WaitGroups are in play: one that tracks the readers being launched, and
// one that tracks the readers themselves. Only one of them says when the
// merged channel may be closed.
//
// Examples:
//
//	CollectSamples({"a": [1 2]}, render)         => ["a=1" "a=2"]
//	CollectSamples({"a": [1], "b": [2]}, render) => ["a=1" "b=2"]
//	CollectSamples(nil, render)                  => []
func CollectSamples(shards map[string][]int, render func(shard string, value int) string) []string {
	out := []string{}
	if len(shards) == 0 {
		return out
	}

	merged := make(chan string)

	var launched sync.WaitGroup
	var readers sync.WaitGroup

	launched.Add(1)
	go func() {
		defer launched.Done()
		for shard, values := range shards {
			readers.Add(1)
			go func(shard string, values []int) {
				defer readers.Done()
				for _, v := range values {
					merged <- render(shard, v)
				}
			}(shard, values)
		}
	}()

	// CHANGE CODE BELOW THIS LINE
	go func() {
		launched.Wait()
		close(merged)
	}()
	// CHANGE CODE ABOVE THIS LINE

	for sample := range merged {
		out = append(out, sample)
	}

	sort.Strings(out)
	return out
}
