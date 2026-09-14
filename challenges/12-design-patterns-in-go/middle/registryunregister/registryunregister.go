// Package registryunregister — Gopher Workplace challenge.
package registryunregister

import (
	"errors"
	"sync"
)

var (
	// ErrDuplicate is returned by Register when the name is already taken.
	ErrDuplicate = errors.New("registryunregister: name already registered")
	// ErrEmptyName is returned by Register for an empty name.
	ErrEmptyName = errors.New("registryunregister: name must not be empty")
	// ErrNilCodec is returned by Register for a nil codec.
	ErrNilCodec = errors.New("registryunregister: codec must not be nil")
	// ErrNotFound is returned by Encode for an unregistered name.
	ErrNotFound = errors.New("registryunregister: no such codec")
)

// Codec is what the registry stores: a named implementation, looked up at run
// time by a name that came from configuration or a request header.
type Codec interface {
	Encode(s string) string
}

// CodecFunc adapts a plain function to Codec.
type CodecFunc func(string) string

// Encode implements Codec.
func (f CodecFunc) Encode(s string) string { return f(s) }

// Registry maps names to codecs. Registration is usually a start-up act, but
// unregistration is not a symmetry exercise: plug-ins are unloaded, test doubles
// are installed and removed, and a name that is freed has to be reusable.
//
// The zero Registry is not usable; build one with New.
type Registry struct {
	mu     sync.RWMutex
	codecs map[string]Codec
}

// New returns an empty registry.
func New() *Registry {
	return &Registry{codecs: make(map[string]Codec)}
}

// Register adds c under name. An empty name is ErrEmptyName, a nil codec is
// ErrNilCodec, and a name that is already taken is ErrDuplicate. A name freed by
// Unregister may be registered again.
//
// Examples:
//
//	r.Register("gzip", c)  => nil
//	r.Register("gzip", c)  => ErrDuplicate
//	r.Register("", c)      => ErrEmptyName
func (r *Registry) Register(name string, c Codec) error {
	// TODO(candidate): validate, refuse a duplicate, then store.
	panic("not implemented")
}

// Unregister removes name and reports whether it was there. Removing a name that
// was never registered is not an error — callers unregister from defers and
// cleanup paths where "already gone" is a normal outcome.
//
// Examples:
//
//	r.Unregister("gzip")     => true
//	r.Unregister("gzip")     => false
//	r.Lookup("gzip")         => nil, false
func (r *Registry) Unregister(name string) bool {
	// TODO(candidate): remove the entry and report whether it existed.
	panic("not implemented")
}

// Lookup returns the codec registered under name.
//
// Examples:
//
//	c, ok := r.Lookup("gzip")   => the codec, true
//	c, ok := r.Lookup("brotli") => nil, false
func (r *Registry) Lookup(name string) (Codec, bool) {
	// TODO(candidate): report the registered codec, if any.
	panic("not implemented")
}

// Len reports how many codecs are registered.
func (r *Registry) Len() int {
	// TODO(candidate): report the number of live registrations.
	panic("not implemented")
}

// Names returns every registered name in sorted order, so callers — help output,
// error messages, tests — see a stable list rather than Go's randomised map
// order. It returns an empty (non-nil) slice for an empty registry.
//
// Examples:
//
//	r.Names()  => ["deflate", "gzip"]
func (r *Registry) Names() []string {
	// TODO(candidate): collect the live names in sorted order.
	panic("not implemented")
}

// Encode looks name up and encodes s with it. An unknown name returns
// ErrNotFound, so a caller cannot silently get the input back unencoded.
//
// Examples:
//
//	r.Encode("gzip", "hi")    => "gzip(hi)", nil
//	r.Encode("brotli", "hi")  => "", ErrNotFound
func (r *Registry) Encode(name, s string) (string, error) {
	// TODO(candidate): resolve the codec, then use it.
	panic("not implemented")
}
