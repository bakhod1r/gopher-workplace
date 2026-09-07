// Package thumbnailer — Gopher Workplace challenge.
package thumbnailer

import "sync"

// Report is one finished unit of work: which input produced it and how much it
// weighed.
type Report struct {
	Name  string
	Count int
}

// RenderThumbnails runs render over every item concurrently and returns one Report
// per item, in input order. Report i must describe item i.
//
// Examples:
//
//	RenderThumbnails([]string{"aa", "b"}, length) => [{aa 2} {b 1}]
//	RenderThumbnails([]string{"x"}, length)       => [{x 1}]
//	RenderThumbnails(nil, length)                 => []
func RenderThumbnails(assets []string, render func(string) int) []Report {
	reports := make([]Report, len(assets))
	var wg sync.WaitGroup

	// CHANGE CODE BELOW THIS LINE
	var current Report

	for i, item := range assets {
		current.Name = item
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			current.Count = render(current.Name)
			reports[i] = current
		}(i)
	}
	// CHANGE CODE ABOVE THIS LINE

	wg.Wait()
	return reports
}
