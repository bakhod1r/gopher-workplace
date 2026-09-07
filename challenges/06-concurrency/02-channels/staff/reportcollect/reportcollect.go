// Package reportcollect — Gopher Workplace challenge.
package reportcollect

import "sync"

// Report is one shard's contribution to the nightly rollup.
type Report struct {
	Shard int
	Rows  int
}

// Collect fans out one goroutine per shard, gathers every report, and returns
// them. The result channel is unbuffered on purpose: reports are large, and
// buffering one per shard would hold the whole fleet's rollup in memory at
// once. Collect must therefore consume reports as they are produced.
//
// Examples:
//
//	Collect([]int{1, 2}, build) => two reports, one per shard
//	Collect(nil, build)         => an empty slice
func Collect(shards []int, build func(shard int) Report) []Report {
	out := make(chan Report)

	var wg sync.WaitGroup
	wg.Add(len(shards))
	for _, s := range shards {
		go func(s int) {
			defer wg.Done()
			out <- build(s)
		}(s)
	}

	// CHANGE CODE BELOW THIS LINE
	wg.Wait()
	close(out)

	reports := make([]Report, 0, len(shards))
	for r := range out {
		reports = append(reports, r)
	}
	// CHANGE CODE ABOVE THIS LINE

	return reports
}
