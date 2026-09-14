// Package poolbounded — Gopher Workplace challenge.
package poolbounded

import (
	"context"
	"errors"
	"sync"
)

// ErrClosed is returned by Get once the pool has been closed.
var ErrClosed = errors.New("poolbounded: pool is closed")

// ErrBadSize is returned by New for a size below 1.
var ErrBadSize = errors.New("poolbounded: size must be at least 1")

// Conn stands in for an expensive resource — a database connection, a worker, a
// large scratch buffer. The pool owns exactly Size of them and never makes more:
// that ceiling is the point. An unbounded pool under load is just a slower way to
// exhaust the resource it was protecting.
type Conn struct {
	ID     int
	Closed bool
}

// Pool hands out a fixed set of Conns. Get takes one out of circulation and Put
// returns it; when none is available Get waits for one instead of allocating.
type Pool struct {
	free   chan *Conn
	size   int
	closed chan struct{}
	// once makes Close idempotent even when two goroutines call it.
	once sync.Once
}

// New builds a pool of size Conns, numbered 1..size by factory, all available.
// A size below 1 is ErrBadSize.
//
// Examples:
//
//	New(0, f)  => nil, ErrBadSize
//	p, _ := New(2, func(id int) *Conn { return &Conn{ID: id} })
//	p.Available()  => 2
func New(size int, factory func(id int) *Conn) (*Pool, error) {
	// TODO(candidate): reject a bad size, then build and fill the pool.
	panic("not implemented")
}

// Size reports the fixed number of Conns the pool owns.
func (p *Pool) Size() int { return p.size }

// Available reports how many Conns are idle in the pool right now.
func (p *Pool) Available() int {
	// TODO(candidate): report how many are parked, without taking one.
	panic("not implemented")
}

// TryGet takes an idle Conn if there is one and reports whether it got one. It
// never blocks — a caller that would rather do something else than wait uses
// this.
//
// Examples:
//
//	c, ok := p.TryGet()  => a conn, true
//	// with the pool empty:
//	c, ok := p.TryGet()  => nil, false
func (p *Pool) TryGet() (*Conn, bool) {
	// TODO(candidate): take an idle conn only if one is there.
	panic("not implemented")
}

// Get takes a Conn out of the pool, waiting until one is available. It returns
// ctx.Err() if the context is done first, and ErrClosed if the pool is closed —
// waiting forever for a pool nobody will refill is the failure mode this
// signature exists to prevent.
//
// Examples:
//
//	c, err := p.Get(context.Background())       // waits for a Put
//	c, err := p.Get(cancelledCtx)               => nil, context.Canceled
func (p *Pool) Get(ctx context.Context) (*Conn, error) {
	// TODO(candidate): wait for a conn, the context, or the close.
	panic("not implemented")
}

// Put returns c to the pool, unblocking one waiting Get. A nil Conn is ignored,
// and returning a Conn to a closed pool closes the Conn instead of parking it.
//
// Put never blocks: the pool owns exactly Size conns, so there is always room
// for one that came from it.
//
// Examples:
//
//	p.Put(c)    // Available() goes up by one
//	p.Put(nil)  // no-op
func (p *Pool) Put(c *Conn) {
	// TODO(candidate): park the conn, or close it if the pool is closed.
	panic("not implemented")
}

// Close shuts the pool down: every idle Conn is marked Closed, waiting and later
// Gets fail with ErrClosed. It is idempotent.
//
// Conns currently checked out are closed when they are Put back.
//
// Examples:
//
//	p.Close(); p.Get(context.Background())  => nil, ErrClosed
//	p.Close()                               // no-op, no panic
func (p *Pool) Close() {
	// TODO(candidate): release every waiter and close the idle conns, once.
	panic("not implemented")
}
