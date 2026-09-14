// Package orderbookpair — Gopher Workplace challenge.
package orderbookpair

import "sync"

// Book holds the top of an order book. Bid and ask are always updated together
// from the exchange feed goroutine; the pricing engine reads them from its own
// goroutines and must always see a matched pair.
type Book struct {
	mu  sync.Mutex
	bid int64
	ask int64
}

// Quote installs a new top of book. The exchange feed guarantees ask >= bid.
func (b *Book) Quote(bid, ask int64) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.bid = bid
	b.ask = ask
}

// Spread returns ask minus bid for the current top of book.
//
// Examples:
//
//	zero value          => 0
//	Quote(100, 110)     => 10
//	Quote(2000, 2001)   => 1
func (b *Book) Spread() int64 {
	// CHANGE CODE BELOW THIS LINE
	return b.ask - b.bid
	// CHANGE CODE ABOVE THIS LINE
}
