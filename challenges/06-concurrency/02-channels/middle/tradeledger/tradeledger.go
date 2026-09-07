// Package tradeledger — Gopher Workplace challenge.
package tradeledger

// MergeTradeFeeds merges two already ascending feeds of trade sequence numbers
// from the east and west matching engines into one ascending stream. Every
// number from both feeds appears in the output, duplicates included. The
// returned channel is closed once both feeds are drained.
//
// Examples:
//
//	east: 1,4,9 west: 2,3   => 1 2 3 4 9
//	east: 1,2   west: (none) => 1 2
//	east: 5     west: 5      => 5 5
func MergeTradeFeeds(east, west <-chan int) <-chan int {
	// TODO(candidate): implement this.
	panic("not implemented")
}
