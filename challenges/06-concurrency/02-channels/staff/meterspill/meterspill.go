// Package meterspill — Gopher Workplace challenge.
package meterspill

// Sample is one metered usage record for a billing account.
type Sample struct {
	Account string
	Units   int64
}

// Meter forwards every usage sample from in to out and closes out when in is
// drained. Billing is the consumer: a sample that does not arrive is revenue
// that is never invoiced, so the meter must apply backpressure to the producer
// rather than shed load when the consumer falls behind.
//
// Examples:
//
//	Meter(in, out) => every sample sent to in arrives on out, in order
//	in closed empty => out is closed with nothing sent
func Meter(in <-chan Sample, out chan<- Sample) {
	for s := range in {
		// CHANGE CODE BELOW THIS LINE
		select {
		case out <- s:
		default:
		}
		// CHANGE CODE ABOVE THIS LINE
	}
	close(out)
}
