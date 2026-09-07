// Package ledgerstream — Gopher Workplace challenge.
package ledgerstream

// Entry is one posted ledger line handed to the settlement writer.
type Entry struct {
	Account string
	Amount  int64
	Seq     int64
}

// StreamEntries builds n ledger entries with build and streams them to out,
// closing it when the last one has been sent. Sequence numbers start at 1.
// The receiver owns every entry it takes: it may hold the pointer for as long
// as it likes, and the value it reads must be the value that was sent.
//
// Examples:
//
//	StreamEntries(out, 3, build) => out receives entries with Seq 1, 2, 3
//	StreamEntries(out, 0, build) => out is closed immediately
func StreamEntries(out chan<- *Entry, n int, build func(i int) (string, int64)) {
	// CHANGE CODE BELOW THIS LINE
	e := &Entry{}
	for i := 0; i < n; i++ {
		account, amount := build(i)
		e.Account = account
		e.Amount = amount
		e.Seq = int64(i + 1)
		out <- e
	}
	// CHANGE CODE ABOVE THIS LINE
	close(out)
}

// CollectEntries drains ch until it is closed and returns everything it saw,
// in arrival order.
func CollectEntries(ch <-chan *Entry) []*Entry {
	out := make([]*Entry, 0, 64)
	for e := range ch {
		out = append(out, e)
	}
	return out
}
