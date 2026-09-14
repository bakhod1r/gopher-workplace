// Package connpool — Gopher Workplace challenge.
package connpool

import (
	"sync"
	"sync/atomic"
)

// Conn is a handle to an upstream database connection.
type Conn struct {
	ID int
}

// Pool hands a bounded set of database connections to request goroutines.
// Connections are dialled lazily — a service that never sees traffic should
// not hold sockets open — and dialling is expensive, so the pool must never do
// it while holding the mutex, and must never dial more than max in total.
// A caller that arrives when every connection is checked out waits for one to
// come back rather than opening a new one.
type Pool struct {
	mu     sync.Mutex
	cond   *sync.Cond
	idle   []*Conn
	open   int
	max    int
	closed bool
	dial   func(id int) *Conn
	dials  atomic.Int64
}

// NewPool returns a Pool that dials at most max connections with dial. A max
// of zero or less collapses to one.
//
// Examples:
//
//	NewPool(4, d).Dials() => 0
//	NewPool(0, d).Max()   => 1
func NewPool(max int, dial func(id int) *Conn) *Pool {
	// TODO(candidate): build the Pool and attach the Cond to its mutex.
	panic("not implemented")
}

// Get checks out a connection, dialling a new one if the pool is below its
// limit and blocking if it is not. It reports false once the pool is closed.
//
// Examples:
//
//	p := NewPool(2, d); c, ok := p.Get()  => a connection, true
//	p := NewPool(2, d); p.Close(); p.Get() => nil, false
func (p *Pool) Get() (*Conn, bool) {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Put returns a connection to the pool and wakes one waiter. A nil connection
// is ignored; on a closed pool the connection is dropped.
//
// Examples:
//
//	p := NewPool(2, d); c, _ := p.Get(); p.Put(c); p.Idle() => 1
func (p *Pool) Put(c *Conn) {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Close shuts the pool down, discards idle connections and wakes every
// blocked caller. Closing twice is harmless.
//
// Examples:
//
//	p := NewPool(2, d); p.Close(); p.Close(); p.Idle() => 0
func (p *Pool) Close() {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Idle returns how many connections are checked in.
func (p *Pool) Idle() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.idle)
}

// Open returns how many connections the pool currently owns, checked out or
// not.
func (p *Pool) Open() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.open
}

// Dials returns how many connections have ever been dialled.
func (p *Pool) Dials() int64 {
	return p.dials.Load()
}

// Max returns the pool's ceiling.
func (p *Pool) Max() int { return p.max }
