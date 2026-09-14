// Package dbtokenpool — Gopher Workplace challenge.
package dbtokenpool

// Conn is a leased database connection.
type Conn struct {
	ID int
}

// Pool lends out a fixed set of database connections. The tokens channel *is*
// the pool: a connection is held by whoever took it out of the channel, and
// putting it back is what makes it available to the next caller.
type Pool struct {
	tokens chan Conn
	size   int
}

// NewPool returns a Pool holding size connections. A size below one collapses
// to one.
//
// Examples:
//
//	NewPool(4).Available() => 4
//	NewPool(0).Available() => 1
func NewPool(size int) *Pool {
	if size < 1 {
		size = 1
	}
	p := &Pool{tokens: make(chan Conn, size), size: size}
	for i := 0; i < size; i++ {
		p.tokens <- Conn{ID: i}
	}
	return p
}

// With borrows a connection, runs f with it, and returns it to the pool. The
// connection must go back whatever f does — a query that fails is the normal
// case, not an exceptional one, and a pool that shrinks on every error is a
// pool that stops working during exactly the incident that caused the errors.
//
// Examples:
//
//	p.With(func(Conn) error { return nil })      => nil, connection returned
//	p.With(func(Conn) error { return errQuery }) => errQuery, connection returned
func (p *Pool) With(f func(Conn) error) error {
	c := <-p.tokens

	// CHANGE CODE BELOW THIS LINE
	if err := f(c); err != nil {
		return err
	}
	p.tokens <- c
	return nil
	// CHANGE CODE ABOVE THIS LINE
}

// Available reports how many connections are currently idle in the pool.
func (p *Pool) Available() int { return len(p.tokens) }

// Size reports the pool's capacity.
func (p *Pool) Size() int { return p.size }
