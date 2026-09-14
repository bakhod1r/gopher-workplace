// Package strategyregistry — Gopher Workplace challenge.
package strategyregistry

import "errors"

// Errors reported by the registry.
var (
	ErrUnknownStrategy = errors.New("strategyregistry: unknown strategy")
	ErrDuplicate       = errors.New("strategyregistry: strategy already registered")
	ErrEmptyName       = errors.New("strategyregistry: empty name")
	ErrNilStrategy     = errors.New("strategyregistry: nil strategy")
)

// Compress is the strategy: it encodes a payload.
type Compress func(data []byte) []byte

// Registry maps a name to a compression strategy.
//
// It is not safe for concurrent use; callers register at start-up and look up
// afterwards.
type Registry struct {
	// TODO(candidate): store the registered strategies.
}

// NewRegistry returns an empty registry.
func NewRegistry() *Registry {
	// TODO(candidate): return a ready registry.
	panic("not implemented")
}

// Register adds a strategy under name.
//
// An empty name reports ErrEmptyName, a nil strategy ErrNilStrategy, and a name
// already taken reports ErrDuplicate without replacing the existing strategy.
func (r *Registry) Register(name string, c Compress) error {
	// TODO(candidate): validate, then store.
	panic("not implemented")
}

// Get returns the strategy registered under name, or ErrUnknownStrategy.
func (r *Registry) Get(name string) (Compress, error) {
	// TODO(candidate): look the name up.
	panic("not implemented")
}

// Names returns every registered name in sorted order.
func (r *Registry) Names() []string {
	// TODO(candidate): collect and sort the keys.
	panic("not implemented")
}

// Apply compresses data with the named strategy.
//
// An unknown name reports ErrUnknownStrategy and returns nil data.
//
// Examples:
//
//	r.Register("upper", upper); r.Apply("upper", []byte("hi")) => "HI", nil
//	r.Apply("nope", []byte("hi"))                              => nil, ErrUnknownStrategy
func (r *Registry) Apply(name string, data []byte) ([]byte, error) {
	// TODO(candidate): resolve the strategy, then run it.
	panic("not implemented")
}
