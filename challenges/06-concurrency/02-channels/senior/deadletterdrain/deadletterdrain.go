// Package deadletterdrain — Gopher Workplace challenge.
package deadletterdrain

// DrainDeadLetters collects dead-lettered messages until the queue is closed
// or the worker is asked to stop. Stopping means "take no new work", not
// "throw work away": messages already buffered in the queue are still
// collected, and the drain returns as soon as the buffer is empty.
//
// Examples:
//
//	queue m1,m2 (closed), stop open   => [m1 m2]
//	queue m1 (buffered), stop closed  => [m1]
//	queue empty and open, stop closed => nil
func DrainDeadLetters(queue <-chan string, stop <-chan struct{}) []string {
	var drained []string

	for {
		select {
		case message, ok := <-queue:
			if !ok {
				return drained
			}
			drained = append(drained, message)
		case <-stop:
			for {
				select {
				case message, ok := <-queue:
					if !ok {
						return drained
					}
					drained = append(drained, message)
					// CHANGE CODE BELOW THIS LINE
					// CHANGE CODE ABOVE THIS LINE
				}
			}
		}
	}
}
