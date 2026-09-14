// Package factorytablebug — Gopher Workplace challenge.
package factorytablebug

import (
	"errors"
	"sync"
)

// ErrUnknownKind is reported for a kind nothing has registered.
var ErrUnknownKind = errors.New("factorytablebug: unknown kind")

// Handler is what the factories produce.
type Handler interface {
	Handle(req string) string
}

// EchoHandler returns the request with its kind prefixed.
type EchoHandler struct{ Prefix string }

// Handle implements Handler.
func (e EchoHandler) Handle(req string) string { return e.Prefix + ":" + req }

// Constructor builds a Handler.
type Constructor func() Handler

// Factory resolves kinds to handlers, memoising each kind's product so repeated
// lookups of the same kind are cheap.
//
// Create is called from every request goroutine, and kinds are registered while
// the service is running (plugins register on load), so both operations happen
// concurrently.
type Factory struct {
	mu    sync.RWMutex
	ctors map[string]Constructor
	cache map[string]Handler
}

// NewFactory returns an empty factory.
func NewFactory() *Factory {
	return &Factory{
		ctors: make(map[string]Constructor),
		cache: make(map[string]Handler),
	}
}

// Register adds a constructor. Registering a kind again replaces it and drops any
// cached product for that kind.
func (f *Factory) Register(kind string, c Constructor) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.ctors[kind] = c
	delete(f.cache, kind)
}

// Create returns the handler for kind, building and memoising it on first use.
//
// Examples:
//
//	f.Register("echo", func() Handler { return EchoHandler{Prefix: "echo"} })
//	f.Create("echo") => EchoHandler{"echo"}, nil
//	f.Create("nope") => nil, ErrUnknownKind
func (f *Factory) Create(kind string) (Handler, error) {
	f.mu.RLock()
	h, ok := f.cache[kind]
	f.mu.RUnlock()
	if ok {
		return h, nil
	}

	f.mu.RLock()
	ctor, ok := f.ctors[kind]
	f.mu.RUnlock()
	if !ok {
		return nil, ErrUnknownKind
	}

	h = ctor()
	// CHANGE CODE BELOW THIS LINE
	f.cache[kind] = h
	// CHANGE CODE ABOVE THIS LINE
	return h, nil
}

// Kinds returns how many constructors are registered.
func (f *Factory) Kinds() int {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return len(f.ctors)
}
