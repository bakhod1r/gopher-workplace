// Package logtee — Gopher Workplace challenge.
package logtee

// Tee splits one log stream into two: one for the local file writer, one for the
// remote shipper. Both consumers see every line, and both streams close when the
// source does — the writers flush and close their files on that close, so a
// stream that never ends is a log file that is never flushed.
//
// The two consumers run at different speeds and neither may block the other for
// longer than a line.
//
// Examples:
//
//	Tee(closed(a, b))  => both outputs carry a, b, then close
func Tee(in <-chan string) (<-chan string, <-chan string) {
	local := make(chan string)
	remote := make(chan string)

	go func() {
		// CHANGE CODE BELOW THIS LINE
		defer close(local)
		// CHANGE CODE ABOVE THIS LINE

		for line := range in {
			l, r := local, remote
			for l != nil || r != nil {
				select {
				case l <- line:
					l = nil
				case r <- line:
					r = nil
				}
			}
		}
	}()

	return local, remote
}
