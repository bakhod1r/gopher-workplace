// Package connlease — Gopher Workplace challenge.
package connlease

import "sync"

// Lease is a borrowed connection. It is returned exactly once, however many
// paths the caller's error handling takes.
type Lease struct {
	ID       int
	returned bool
}

// Pool hands out a fixed number of connections. The count is the database's
// hard limit, so lending out more than it holds does not slow this service
// down — the database starts refusing connections for everybody.
//
// Callers are not careful: a request that retries, or that returns the lease in
// both a defer and an error branch, will call Put twice. The pool has to be the
// component that knows how many connections exist.
type Pool struct {
	mu       sync.Mutex
	free     *sync.Cond
	capacity int
	freeIDs  []int
}

// NewPool returns a pool of capacity connections.
func NewPool(capacity int) *Pool {
	p := &Pool{capacity: capacity}
	p.free = sync.NewCond(&p.mu)
	for i := 0; i < capacity; i++ {
		p.freeIDs = append(p.freeIDs, i)
	}
	return p
}

// Available reports how many connections are currently free.
func (p *Pool) Available() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.freeIDs)
}

// Get borrows a connection, waiting until one is free.
func (p *Pool) Get() *Lease {
	p.mu.Lock()
	defer p.mu.Unlock()

	for len(p.freeIDs) == 0 {
		p.free.Wait()
	}

	id := p.freeIDs[len(p.freeIDs)-1]
	p.freeIDs = p.freeIDs[:len(p.freeIDs)-1]
	return &Lease{ID: id}
}

// Put returns a lease to the pool. Returning the same lease twice must have no
// effect the second time.
//
// Examples:
//
//	l := p.Get(); p.Put(l); p.Put(l)  => the pool holds one copy of l, not two
func (p *Pool) Put(l *Lease) {
	p.mu.Lock()
	defer p.mu.Unlock()

	// CHANGE CODE BELOW THIS LINE
	p.freeIDs = append(p.freeIDs, l.ID)
	p.free.Signal()
	// CHANGE CODE ABOVE THIS LINE
}
