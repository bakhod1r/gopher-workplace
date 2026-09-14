// Package shardworkers — Gopher Workplace challenge.
package shardworkers

import "sync"

// Result is one shard's reindex outcome.
type Result struct {
	Shard int
	Docs  int
}

// Reindex runs workers goroutines over the shard ids in jobs, sending one
// Result per shard to out and closing out when — and only when — every worker
// has finished. The caller ranges over out, so the close is the signal that the
// reindex is complete.
//
// Examples:
//
//	Reindex(jobs, 4, index) => out receives one Result per shard, then closes
//	Reindex(jobs, 0, index) => workers collapses to 1
func Reindex(jobs <-chan int, workers int, index func(shard int) int) <-chan Result {
	if workers < 1 {
		workers = 1
	}
	out := make(chan Result)

	var wg sync.WaitGroup
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func() {
			defer wg.Done()
			for shard := range jobs {
				out <- Result{Shard: shard, Docs: index(shard)}
			}
		}()
	}

	// CHANGE CODE BELOW THIS LINE
	go func() {
		wg.Wait()
	}()
	go func() {
		close(out)
	}()
	// CHANGE CODE ABOVE THIS LINE

	return out
}
