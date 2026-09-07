// Package gracefulflush — Gopher Workplace challenge.
package gracefulflush

// CommitOffsets tracks consumer-group offsets and commits the newest one every
// `every` messages, which keeps the commit rate down. When the partition
// stream ends or the consumer is stopped, whatever is still pending must be
// committed too — otherwise the group replays those messages after a restart.
// An `every` of zero or less commits every offset.
//
// Examples:
//
//	offsets 1,2,3 every 2 => [2 3]
//	offsets 1,2   every 2 => [2]
//	offsets 1     every 5 => [1]
func CommitOffsets(offsets <-chan int, every int, stop <-chan struct{}) []int {
	if every < 1 {
		every = 1
	}

	var (
		committed []int
		pending   int
		seen      int
	)

	for {
		select {
		case offset, ok := <-offsets:
			if !ok {
				// CHANGE CODE BELOW THIS LINE
				return committed
				// CHANGE CODE ABOVE THIS LINE
			}
			pending, seen = offset, seen+1
			if seen == every {
				committed = append(committed, pending)
				seen = 0
			}
		case <-stop:
			if seen > 0 {
				committed = append(committed, pending)
			}
			return committed
		}
	}
}
