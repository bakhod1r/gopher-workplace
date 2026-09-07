// Package logbroadcast — Gopher Workplace challenge.
package logbroadcast

// BroadcastLog tails one log stream to several independent subscribers. Every
// subscriber gets its own buffered channel and its own consumer goroutine, so
// a slow subscriber cannot hold up the publisher or the other subscribers —
// the head-of-line blocking that turns one wedged consumer into a stalled
// pipeline.
//
// The result maps each subscriber to the lines it wrote, in stream order.
// Closing done stops the publisher and every subscriber.
//
// Examples:
//
//	BroadcastLog(open done, ["l1"], ["archive" "live"], write) => {archive:[archive<l1] live:[live<l1]}
//	BroadcastLog(open done, nil, ["archive"], write)           => {archive:[]}
//	BroadcastLog(closed done, ["l1"], ["archive"], write)      => {archive:[]}
func BroadcastLog(done <-chan struct{}, lines []string, subscribers []string, write func(subscriber, line string) string) map[string][]string {
	// TODO(candidate): implement this.
	panic("not implemented")
}
