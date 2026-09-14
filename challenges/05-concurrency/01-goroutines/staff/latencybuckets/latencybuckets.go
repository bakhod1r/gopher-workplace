// Package latencybuckets — Gopher Workplace challenge.
package latencybuckets

import "sync"

// BuildHistogram bins request latencies into buckets, sharing the work across
// workers goroutines. The histogram feeds the latency SLO dashboard, so every
// sample has to land in exactly one bucket.
//
// Examples:
//
//	BuildHistogram([]int{0, 1, 1}, 2, 1) => [1 2]
//	BuildHistogram(nil, 4, 4)            => []
//	BuildHistogram(samples, 0, 4)        => []
func BuildHistogram(latencies []int, buckets, workers int) []int64 {
	if len(latencies) == 0 || buckets <= 0 || workers <= 0 {
		return nil
	}

	histogram := make([]int64, buckets)
	var wg sync.WaitGroup

	chunk := (len(latencies) + workers - 1) / workers
	for start := 0; start < len(latencies); start += chunk {
		end := start + chunk
		if end > len(latencies) {
			end = len(latencies)
		}

		wg.Add(1)
		go func(part []int) {
			defer wg.Done()
			// CHANGE CODE BELOW THIS LINE
			for _, latency := range part {
				histogram[latency%buckets]++
			}
			// CHANGE CODE ABOVE THIS LINE
		}(latencies[start:end])
	}

	wg.Wait()
	return histogram
}
