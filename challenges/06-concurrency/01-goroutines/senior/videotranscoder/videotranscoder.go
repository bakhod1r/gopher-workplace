// Package videotranscoder — Gopher Workplace challenge.
package videotranscoder

import "sync"

// Report is one finished unit of work: which input produced it and how much it
// weighed.
type Report struct {
	Name  string
	Count int
}

// TranscodeClips runs transcode over every item concurrently and returns one Report
// per item, in input order. Report i must describe item i.
//
// Examples:
//
//	TranscodeClips([]string{"aa", "b"}, length) => [{aa 2} {b 1}]
//	TranscodeClips([]string{"x"}, length)       => [{x 1}]
//	TranscodeClips(nil, length)                 => []
func TranscodeClips(clips []string, transcode func(string) int) []Report {
	reports := make([]Report, len(clips))
	var wg sync.WaitGroup

	// CHANGE CODE BELOW THIS LINE
	var current Report

	for i, item := range clips {
		current.Name = item
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			current.Count = transcode(current.Name)
			reports[i] = current
		}(i)
	}
	// CHANGE CODE ABOVE THIS LINE

	wg.Wait()
	return reports
}
