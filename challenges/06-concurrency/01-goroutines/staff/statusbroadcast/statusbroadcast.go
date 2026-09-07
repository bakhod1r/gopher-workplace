// Package statusbroadcast — Gopher Workplace challenge.
package statusbroadcast

import "sync"

// CollectStatuses polls every node on its own goroutine and returns the status
// lines they report, one per node, in whatever order they arrive. The channel
// is closed exactly once, by whoever knows that no sender is left.
//
// Examples:
//
//	CollectStatuses([]string{"a", "b"}, poll) => 2 status lines
//	CollectStatuses(nil, poll)                => []
//	CollectStatuses([]string{"a"}, poll)      => 1 status line
func CollectStatuses(nodes []string, poll func(string) string) []string {
	if len(nodes) == 0 {
		return nil
	}

	updates := make(chan string)
	var wg sync.WaitGroup
	wg.Add(len(nodes))

	// CHANGE CODE BELOW THIS LINE
	for _, node := range nodes {
		go func(node string) {
			defer wg.Done()
			updates <- poll(node)
			close(updates)
		}(node)
	}
	// CHANGE CODE ABOVE THIS LINE

	out := make([]string, 0, len(nodes))
	for update := range updates {
		out = append(out, update)
	}
	return out
}
