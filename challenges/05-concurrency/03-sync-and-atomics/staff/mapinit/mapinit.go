// Package mapinit — Gopher Workplace challenge.
package mapinit

import "sync"

// Conn is a pooled upstream connection. Building one opens a socket and
// performs a TLS handshake, so it is expensive, and every extra one that is
// built and then dropped on the floor stays open on the upstream until it times
// out.
type Conn struct {
	Region string
}

// Registry hands out one shared connection per region, building it on first
// use. Two callers asking for the same region must receive the *same* Conn, and
// the builder must run exactly once per region however many callers arrive at
// the same moment.
type Registry struct {
	conns sync.Map // region → *Conn
}

// Get returns the connection for region, building it if this is the first ask.
//
// Examples:
//
//	r.Get("eu", build); r.Get("eu", build)  => same *Conn, build called once
func (r *Registry) Get(region string, build func() *Conn) *Conn {
	// CHANGE CODE BELOW THIS LINE
	if v, ok := r.conns.Load(region); ok {
		return v.(*Conn)
	}

	c := build()
	r.conns.Store(region, c)
	return c
	// CHANGE CODE ABOVE THIS LINE
}
