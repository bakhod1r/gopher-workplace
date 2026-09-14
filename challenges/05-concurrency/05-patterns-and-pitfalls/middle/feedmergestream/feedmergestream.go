// Package feedmergestream — Gopher Workplace challenge.
package feedmergestream

// MergeFeeds fans several social feed pollers into one timeline stream. Each
// source gets its own producer goroutine writing to a shared merged channel;
// a closer goroutine waits for all of them and closes it, which is what ends
// the collector.
//
// The merged timeline is returned sorted, because fan-in order is scheduler
// order and a timeline that changes between runs is untestable. Every stage
// selects on done, so closing done stops the merge with no goroutine left
// blocked on a send.
//
// Examples:
//
//	MergeFeeds(open done, {"tw": ["a"], "fb": ["b"]}, render) => ["fb/b" "tw/a"]
//	MergeFeeds(open done, nil, render)                        => []
//	MergeFeeds(closed done, {"tw": ["a"]}, render)            => []
func MergeFeeds(done <-chan struct{}, feeds map[string][]string, render func(source, post string) string) []string {
	// TODO(candidate): implement this.
	panic("not implemented")
}
