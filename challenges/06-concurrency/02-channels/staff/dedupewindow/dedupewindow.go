// Package dedupewindow — Gopher Workplace challenge.
package dedupewindow

// Dedupe forwards ids from in, suppressing any id it has already seen within the
// last window ids.
//
// The upstream broker interleaves retries with new traffic, so a duplicate
// almost never arrives immediately after its original — it arrives a few
// messages later, behind whatever else was in flight. Suppressing only
// back-to-back repeats catches the one case that does not happen.
//
// The window is finite so the stage's memory is bounded: an id older than
// window messages is forgotten and will be forwarded again.
//
// Examples:
//
//	window 3, in: a b a c a  => a b c   (the second a is 2 back, the third 4 back)
func Dedupe(in <-chan string, window int) <-chan string {
	out := make(chan string)

	go func() {
		defer close(out)

		// CHANGE CODE BELOW THIS LINE
		var previous string
		var have bool

		for id := range in {
			if have && id == previous {
				continue
			}
			previous, have = id, true

			out <- id
		}
		// CHANGE CODE ABOVE THIS LINE
	}()

	return out
}
