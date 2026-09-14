// Package mergedrain — Gopher Workplace challenge.
package mergedrain

// Merge combines the primary and secondary event streams into one. The two
// sources are independent — the secondary region often closes minutes before
// the primary — and every event from both must reach the consumer before the
// merged stream closes.
//
// Examples:
//
//	Merge(closed(1,2), closed(3))  => 1,2,3 in some order, then close
func Merge(primary, secondary <-chan int) <-chan int {
	out := make(chan int)

	go func() {
		defer close(out)
		// CHANGE CODE BELOW THIS LINE
		for {
			select {
			case v, ok := <-primary:
				if !ok {
					return
				}
				out <- v
			case v, ok := <-secondary:
				if !ok {
					return
				}
				out <- v
			}
		}
		// CHANGE CODE ABOVE THIS LINE
	}()

	return out
}
