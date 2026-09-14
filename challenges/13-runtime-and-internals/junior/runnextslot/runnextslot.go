// Package runnextslot — Gopher Workplace challenge.
package runnextslot

// P models one processor's local run queue the way the Go scheduler keeps it:
// a single runnext slot holding the most recently readied goroutine, plus a
// FIFO queue behind it. The runnext slot is what gives a just-woken goroutine
// its head start; it holds one goroutine and one only.
type P struct {
	runnext string   // "" means the slot is empty
	queue   []string // FIFO, oldest first
}

// Ready makes goroutine g runnable on p. g takes the runnext slot, and
// whatever was already in the slot is kicked to the back of the FIFO queue.
//
// Examples:
//
//	var p P; p.Ready("g1"); p.Ready("g2") // runnext=g2, queue=[g1]
func (p *P) Ready(g string) {
	panic("not implemented")
}

// Run picks the next goroutine to execute and removes it from p: the runnext
// slot wins if it is occupied, otherwise the front of the FIFO queue. The
// second result is false when p has nothing runnable.
//
// Examples:
//
//	var p P; p.Ready("g1"); p.Run() => "g1", true
func (p *P) Run() (string, bool) {
	panic("not implemented")
}

// Len reports how many goroutines are runnable on p, runnext included.
func (p *P) Len() int {
	panic("not implemented")
}
