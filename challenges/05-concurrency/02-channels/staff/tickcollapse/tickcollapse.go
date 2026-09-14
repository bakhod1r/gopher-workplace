// Package tickcollapse — Gopher Workplace challenge.
package tickcollapse

// Collapse forwards gauge readings from src to out, keeping only the most
// recent one when the consumer is slower than the producer.
//
// The gauge is a level, not an event: a reading that has been superseded has no
// value at all. So the producer must never be held up, and when the consumer
// finally asks for a reading it must get the *latest* one, not the next one in
// a queue of stale readings.
//
// out is closed after the final reading has been delivered.
//
// Examples:
//
//	src produces 0..999_999 while the consumer reads a handful
//	  => the consumer sees increasing, recent readings — never a backlog
func Collapse(src <-chan int, out chan<- int) {
	defer close(out)

	// CHANGE CODE BELOW THIS LINE
	for v := range src {
		out <- v
	}
	// CHANGE CODE ABOVE THIS LINE
}
