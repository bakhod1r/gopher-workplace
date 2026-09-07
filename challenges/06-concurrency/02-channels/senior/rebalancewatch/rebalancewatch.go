// Package rebalancewatch — Gopher Workplace challenge.
package rebalancewatch

// WatchAssignments streams the partition assignments the coordinator hands
// out, stopping at the first revoke notice — a revoke means this member's
// generation is over. Consumers range over the returned channel, so it is
// closed on every exit path.
//
// Examples:
//
//	notices p1,p2        => p1 p2, then closed
//	notices p1,revoke,p2 => p1, then closed
//	notices (none)       => closed immediately
func WatchAssignments(notices []string, revoke string) <-chan string {
	out := make(chan string)

	go func() {
		for _, notice := range notices {
			if notice == revoke {
				// CHANGE CODE BELOW THIS LINE
				return
				// CHANGE CODE ABOVE THIS LINE
			}
			out <- notice
		}
		close(out)
	}()

	return out
}
