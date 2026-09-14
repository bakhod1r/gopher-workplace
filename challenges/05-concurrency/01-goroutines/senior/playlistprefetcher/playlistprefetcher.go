// Package playlistprefetcher — Gopher Workplace challenge.
package playlistprefetcher

import "sync"

// PrefetchPlaylists runs prefetch over every item concurrently and returns the counts in
// input order. The caller owns the returned slice, so it is copied out of the
// shared buffer the goroutines write into — but only once they are all done.
//
// Examples:
//
//	PrefetchPlaylists([]string{"aa", "b"}, length) => [2 1]
//	PrefetchPlaylists([]string{"x"}, length)       => [1]
//	PrefetchPlaylists(nil, length)                 => []
func PrefetchPlaylists(playlists []string, prefetch func(string) int) []int {
	counts := make([]int, len(playlists))
	var wg sync.WaitGroup

	for i, item := range playlists {
		wg.Add(1)
		go func(i int, item string) {
			defer wg.Done()
			counts[i] = prefetch(item)
		}(i, item)
	}

	// CHANGE CODE BELOW THIS LINE
	snapshot := append([]int(nil), counts...)
	wg.Wait()
	// CHANGE CODE ABOVE THIS LINE

	return snapshot
}
