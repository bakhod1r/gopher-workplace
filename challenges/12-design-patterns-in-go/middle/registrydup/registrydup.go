// Package registrydup — Gopher Workplace challenge.
package registrydup

import "errors"

// Sentinel errors reported by Register.
var (
	ErrDuplicate  = errors.New("registrydup: name already registered")
	ErrEmptyName  = errors.New("registrydup: name is empty")
	ErrNilHandler = errors.New("registrydup: handler is nil")
)

// Handler processes a request body and returns the response.
type Handler func(string) string

// Registry maps a route name to its handler.
//
// The zero Registry is ready to use.
type Registry struct {
	handlers map[string]Handler
}

// Register stores h under name and returns nil.
//
// It refuses to overwrite: registering a name that is already taken returns an
// error wrapping ErrDuplicate and leaves the existing handler in place. An empty
// name is rejected with ErrEmptyName and a nil handler with ErrNilHandler.
//
// Every returned error mentions the offending name, and every rejected call
// leaves the registry exactly as it was.
//
// Examples:
//
//	var r Registry
//	r.Register("ping", ping)   => nil
//	r.Register("ping", pong)   => error, errors.Is(err, ErrDuplicate)
//	r.Register("", ping)       => error, errors.Is(err, ErrEmptyName)
func (r *Registry) Register(name string, h Handler) error {
	// TODO(candidate): validate, refuse duplicates, then store.
	panic("not implemented")
}

// MustRegister calls Register and panics with the returned error if it fails.
// It is meant for package-level registration, where a duplicate is a programming
// error that must not reach production.
//
// Examples:
//
//	r.MustRegister("ping", ping)  // ok
//	r.MustRegister("ping", pong)  // panics
func (r *Registry) MustRegister(name string, h Handler) {
	// TODO(candidate): register, panicking with the error on failure.
	panic("not implemented")
}

// Lookup returns the handler registered under name and whether it was found.
func (r *Registry) Lookup(name string) (Handler, bool) {
	h, ok := r.handlers[name]
	return h, ok
}

// Len reports how many names are registered.
func (r *Registry) Len() int { return len(r.handlers) }
