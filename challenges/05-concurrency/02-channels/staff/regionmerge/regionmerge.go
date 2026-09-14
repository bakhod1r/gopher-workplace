// Package regionmerge — Gopher Workplace challenge.
package regionmerge

// Reading is one metric sample from a regional collector.
type Reading struct {
	Region string
	Value  int64
}

// MergeRegions interleaves two regional feeds into out and closes it once both
// feeds have been fully drained. Each feed is closed by its producer when it
// has no more readings. A feed that has closed contributes nothing more, and
// the merge must keep serving the other feed until it too is done — every
// reading a producer sent has to reach out.
//
// Examples:
//
//	primary sends 2, standby sends 3 => out receives exactly those 5 readings
//	both feeds closed immediately     => out is closed with nothing sent
func MergeRegions(primary, standby <-chan Reading, out chan<- Reading) {
	// CHANGE CODE BELOW THIS LINE
	for {
		select {
		case r, ok := <-primary:
			if !ok {
				close(out)
				return
			}
			out <- r
		case r, ok := <-standby:
			if !ok {
				close(out)
				return
			}
			out <- r
		}
	}
	// CHANGE CODE ABOVE THIS LINE
}
