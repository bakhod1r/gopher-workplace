// Package orderdedupe — Gopher Workplace challenge.
package orderdedupe

// DedupeOrderEvents forwards order events, suppressing any event ID it has
// already seen. At-least-once delivery upstream means the same ID can arrive
// several times; downstream must see each one once, in first-arrival order.
// The returned channel is closed once in is drained.
//
// Examples:
//
//	in: o1,o2,o1     => o1 o2
//	in: o1,o1,o1     => o1
//	in: (closed)     => (nothing)
func DedupeOrderEvents(in <-chan string) <-chan string {
	// TODO(candidate): implement this.
	panic("not implemented")
}
