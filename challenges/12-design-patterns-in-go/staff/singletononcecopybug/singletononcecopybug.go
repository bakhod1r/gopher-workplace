// Package singletononcecopybug — Gopher Workplace challenge.
package singletononcecopybug

import "sync"

// Conn is a pooled connection.
type Conn struct {
	ID int
}

// Pool lazily opens its connection on first use.
type Pool struct {
	name string
	once sync.Once
	conn *Conn
}

// opens counts how many connections have been opened, process-wide.
var opens struct {
	mu sync.Mutex
	n  int
}

// Opens reports how many connections have been opened.
func Opens() int {
	opens.mu.Lock()
	defer opens.mu.Unlock()
	return opens.n
}

// ResetOpens zeroes the counter. It exists for tests.
func ResetOpens() {
	opens.mu.Lock()
	defer opens.mu.Unlock()
	opens.n = 0
}

func dial() *Conn {
	opens.mu.Lock()
	defer opens.mu.Unlock()
	opens.n++
	return &Conn{ID: opens.n}
}

// Name reports the pool's name.
func (p *Pool) Name() string { return p.name }

// Conn returns the pool's connection, opening it on first use.
//
// A pool opens exactly one connection for its lifetime, however many goroutines
// call Conn.
func (p *Pool) Conn() *Conn {
	p.once.Do(func() {
		p.conn = dial()
	})
	return p.conn
}

// registry holds the pools by name.
var registry = map[string]*Pool{}

// Register creates a pool under name and returns it. Registering an existing name
// returns the pool already there.
func Register(name string) *Pool {
	if p, ok := registry[name]; ok {
		return p
	}
	p := &Pool{name: name}
	registry[name] = p
	return p
}

// Lookup returns the pool registered under name.
//
// Every lookup of the same name returns the same pool, so the connection is opened
// once per name and shared by every caller.
//
// Examples:
//
//	Register("primary")
//	Lookup("primary").Conn() == Lookup("primary").Conn()  // true
func Lookup(name string) *Pool {
	// CHANGE CODE BELOW THIS LINE
	p := registry[name]
	if p == nil {
		return nil
	}
	copied := *p
	return &copied
	// CHANGE CODE ABOVE THIS LINE
}
