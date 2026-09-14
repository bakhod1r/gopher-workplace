// Package pricecoalesce — Gopher Workplace challenge.
package pricecoalesce

// Quote is one price tick for a single instrument.
type Quote struct {
	Symbol string
	Cents  int
}

// CoalesceQuotes forwards price ticks to a consumer that may be slower than
// the feed. A tick that is superseded while the consumer is busy is dropped
// rather than queued: the consumer always gets the newest price, never a
// backlog of stale ones. The last tick of the feed is always delivered, no
// tick is delivered twice, and the output is closed once in is drained.
//
// Examples:
//
//	in: q1 (consumer reads each) => q1
//	in: q1,q2,q3 with nobody reading until the feed ends => q3
//	in: (none)                   => (nothing)
func CoalesceQuotes(in <-chan Quote) <-chan Quote {
	// TODO(candidate): implement this.
	panic("not implemented")
}
