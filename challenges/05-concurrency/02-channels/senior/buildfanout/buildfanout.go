// Package buildfanout — Gopher Workplace challenge.
package buildfanout

// StreamBuildLog streams a build's log lines to the follower channel and stops
// early if the follower cancels. The follower ranges over out, so out is
// closed exactly once, on every exit path.
//
// Examples:
//
//	lines l1,l2, no cancel => out: l1 l2, closed
//	lines l1,l2, cancelled => out: closed early
//	lines (none)           => out: closed
func StreamBuildLog(lines []string, out chan string, cancel <-chan struct{}) {
	defer close(out)

	for _, line := range lines {
		select {
		case out <- line:
		case <-cancel:
			// CHANGE CODE BELOW THIS LINE
			close(out)
			return
			// CHANGE CODE ABOVE THIS LINE
		}
	}
}
