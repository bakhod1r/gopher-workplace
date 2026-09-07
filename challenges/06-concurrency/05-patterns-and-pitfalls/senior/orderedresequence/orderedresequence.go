// Package orderedresequence — Gopher Workplace challenge.
package orderedresequence

import "sync"

// EnrichStream enriches a clickstream on a pool of workers but delivers
// downstream in strict stream order: deliver is called exactly once per event,
// from a single goroutine, in the order the events arrived.
//
// The pool finishes out of order, so the collector has to hold early arrivals
// until the event they are waiting behind shows up.
//
// Examples:
//
//	EnrichStream(["a" "b"], 4, enrich, deliver) => ["out:a+geo" "out:b+geo"]
//	EnrichStream(["a"], 4, enrich, deliver)     => ["out:a+geo"]
//	EnrichStream(nil, 4, enrich, deliver)       => []
func EnrichStream(events []string, workers int, enrich func(string) string, deliver func(string) string) []string {
	if len(events) == 0 {
		return []string{}
	}
	if workers < 1 {
		workers = 1
	}

	type result struct {
		seq    int
		record string
	}

	jobs := make(chan int)
	go func() {
		defer close(jobs)
		for i := range events {
			jobs <- i
		}
	}()

	results := make(chan result)

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				results <- result{seq: i, record: enrich(events[i])}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	out := make([]string, 0, len(events))
	// CHANGE CODE BELOW THIS LINE
	for r := range results {
		out = append(out, deliver(r.record))
	}
	// CHANGE CODE ABOVE THIS LINE

	return out
}
