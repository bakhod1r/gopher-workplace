// Package cisharddispatch — Gopher Workplace challenge.
package cisharddispatch

import "sync"

// Report is one finished unit of work: which input produced it and how much it
// weighed.
type Report struct {
	Name  string
	Count int
}

// DispatchShards runs run over every item concurrently and returns one Report
// per item, in input order. Report i must describe item i.
//
// Examples:
//
//	DispatchShards([]string{"aa", "b"}, length) => [{aa 2} {b 1}]
//	DispatchShards([]string{"x"}, length)       => [{x 1}]
//	DispatchShards(nil, length)                 => []
func DispatchShards(shards []string, run func(string) int) []Report {
	reports := make([]Report, len(shards))
	var wg sync.WaitGroup

	// CHANGE CODE BELOW THIS LINE
	var current Report

	for i, item := range shards {
		current.Name = item
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			current.Count = run(current.Name)
			reports[i] = current
		}(i)
	}
	// CHANGE CODE ABOVE THIS LINE

	wg.Wait()
	return reports
}
