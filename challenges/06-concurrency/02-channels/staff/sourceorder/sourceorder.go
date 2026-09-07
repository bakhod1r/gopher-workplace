// Package sourceorder — Gopher Workplace challenge.
package sourceorder

import "sync"

// Record is one change-data-capture row from a shard.
type Record struct {
	Source int
	Seq    int
}

// Merge fans several shard streams into one. Records from *different* shards
// may interleave in any order — they are independent — but the replay order
// *within* a shard is the shard's transaction order and must be preserved
// exactly, or the replica applies an update before the insert it depends on.
//
// The merged stream closes once every source has closed.
//
// Examples:
//
//	Merge(shard0, shard1)  => shard 0's records in shard 0's order, likewise shard 1
func Merge(sources ...<-chan Record) <-chan Record {
	out := make(chan Record)

	var wg sync.WaitGroup
	for _, src := range sources {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// CHANGE CODE BELOW THIS LINE
			var pending sync.WaitGroup
			for r := range src {
				pending.Add(1)
				go func() {
					defer pending.Done()
					out <- r
				}()
			}
			pending.Wait()
			// CHANGE CODE ABOVE THIS LINE
		}()
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}
