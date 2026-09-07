// Package shardaggregator — Gopher Workplace challenge.
package shardaggregator

import "sync"

// Report is one scanner's partial row count for one shard.
type Report struct {
	Shard string
	Rows  int
}

// AggregateShards merges scanner reports into a per-shard row total. The
// reports are split across workers goroutines, and every report contributes to
// exactly one total.
//
// Examples:
//
//	AggregateShards([]Report{{"eu", 2}, {"eu", 3}}, 2) => map[eu:5]
//	AggregateShards(nil, 4)                            => map[]
//	AggregateShards([]Report{{"us", 1}}, 0)            => map[]
func AggregateShards(reports []Report, workers int) map[string]int {
	totals := make(map[string]int)
	if len(reports) == 0 || workers <= 0 {
		return totals
	}

	var mu sync.Mutex
	add := func(shard string, rows int) {
		// CHANGE CODE BELOW THIS LINE
		current := totals[shard]
		mu.Lock()
		totals[shard] = current + rows
		mu.Unlock()
		// CHANGE CODE ABOVE THIS LINE
	}

	var wg sync.WaitGroup
	chunk := (len(reports) + workers - 1) / workers
	for start := 0; start < len(reports); start += chunk {
		end := start + chunk
		if end > len(reports) {
			end = len(reports)
		}

		wg.Add(1)
		go func(part []Report) {
			defer wg.Done()
			for _, report := range part {
				add(report.Shard, report.Rows)
			}
		}(reports[start:end])
	}

	wg.Wait()
	return totals
}
