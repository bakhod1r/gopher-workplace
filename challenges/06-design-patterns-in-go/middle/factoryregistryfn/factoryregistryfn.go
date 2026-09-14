// Package factoryregistryfn — Gopher Workplace challenge.
package factoryregistryfn

import "errors"

// Errors reported by the registry.
var (
	ErrUnknownKind = errors.New("factoryregistryfn: unknown kind")
	ErrDuplicate   = errors.New("factoryregistryfn: kind already registered")
	ErrEmptyKind   = errors.New("factoryregistryfn: empty kind")
	ErrNilFactory  = errors.New("factoryregistryfn: nil factory")
)

// Notifier is what the factories produce.
type Notifier interface {
	Notify(msg string) error
	Kind() string
}

// Constructor builds a Notifier from its raw configuration string.
type Constructor func(config string) (Notifier, error)

// Registry maps a kind to the constructor that builds it.
//
// It is not safe for concurrent use: register at start-up, create afterwards.
type Registry struct {
	// TODO(candidate): store the constructors.
}

// NewRegistry returns an empty registry.
func NewRegistry() *Registry {
	// TODO(candidate): return a ready registry.
	panic("not implemented")
}

// Register adds a constructor under kind.
//
// An empty kind reports ErrEmptyKind, a nil constructor ErrNilFactory, and a kind
// already taken reports ErrDuplicate without replacing the existing constructor.
func (r *Registry) Register(kind string, c Constructor) error {
	// TODO(candidate): validate, then store.
	panic("not implemented")
}

// Kinds returns every registered kind in sorted order.
func (r *Registry) Kinds() []string {
	// TODO(candidate): collect and sort the keys.
	panic("not implemented")
}

// Create builds a Notifier of the given kind.
//
// An unregistered kind reports ErrUnknownKind. A constructor's own error is
// returned unchanged, with a nil Notifier.
//
// Examples:
//
//	r.Register("email", emailCtor)
//	r.Create("email", "ops@example.com") => an email notifier, nil
//	r.Create("sms", "")                  => nil, ErrUnknownKind
func (r *Registry) Create(kind, config string) (Notifier, error) {
	// TODO(candidate): look the kind up, then run its constructor.
	panic("not implemented")
}

// CreateAll builds one Notifier per entry of specs, keyed by kind.
//
// It stops at the first failure and reports it, together with the notifiers built
// so far — the caller may need to close them.
func (r *Registry) CreateAll(specs map[string]string) ([]Notifier, error) {
	// TODO(candidate): build every spec, in sorted kind order.
	panic("not implemented")
}
