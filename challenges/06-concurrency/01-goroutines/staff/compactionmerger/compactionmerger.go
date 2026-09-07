// Package compactionmerger — Gopher Workplace challenge.
package compactionmerger

import "sync"

// MergeSegments compacts a set of on-disk segments into one output block.
// Workers merge their own segment concurrently and claim a slot in the output
// for every record they emit. Every record must land in a slot of its own —
// the output block is the new source of truth, and an overwritten slot is a
// record that no longer exists.
//
// It returns the output block and the number of records written.
//
// Examples:
//
//	MergeSegments([][]string{{"a"}, {"b"}}, 2) => 2 records
//	MergeSegments(nil, 4)                      => [], 0
//	MergeSegments(segments, 0)                 => [], 0
func MergeSegments(segments [][]string, workers int) ([]string, int) {
	if len(segments) == 0 || workers <= 0 {
		return nil, 0
	}

	total := 0
	for _, segment := range segments {
		total += len(segment)
	}

	out := make([]string, total)
	cursor := 0
	var mu sync.Mutex
	var wg sync.WaitGroup

	for _, segment := range segments {
		wg.Add(1)
		go func(segment []string) {
			defer wg.Done()
			for _, record := range segment {
				// CHANGE CODE BELOW THIS LINE
				slot := cursor
				mu.Lock()
				cursor++
				mu.Unlock()
				out[slot] = record
				// CHANGE CODE ABOVE THIS LINE
			}
		}(segment)
	}

	wg.Wait()
	return out, total
}
