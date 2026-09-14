// Package factoryerr — Gopher Workplace challenge.
package factoryerr

import "errors"

// Sentinel errors reported by the factory.
var (
	ErrUnknownKind = errors.New("factoryerr: unknown kind")
	ErrBadConfig   = errors.New("factoryerr: invalid configuration")
)

// UnknownKindError reports the kind that was not recognised.
type UnknownKindError struct {
	Kind string
}

// Error implements error.
func (e *UnknownKindError) Error() string {
	// TODO(candidate): mention the kind.
	panic("not implemented")
}

// Unwrap makes errors.Is(err, ErrUnknownKind) match.
func (e *UnknownKindError) Unwrap() error {
	// TODO(candidate): expose the sentinel.
	panic("not implemented")
}

// Store is what the factory produces.
type Store interface {
	Put(key, value string) error
	Get(key string) (string, bool)
	Kind() string
}

// Config configures a Store.
type Config struct {
	Kind     string
	Capacity int // memory store only; must be positive
	Path     string
	ReadOnly bool
}

// MemStore keeps values in a map, up to Capacity entries.
type MemStore struct {
	data map[string]string
	cap  int
}

// Put implements Store. It reports ErrBadConfig-free behaviour: at capacity it
// returns ErrFull.
func (m *MemStore) Put(key, value string) error {
	if _, ok := m.data[key]; !ok && len(m.data) >= m.cap {
		return ErrFull
	}
	m.data[key] = value
	return nil
}

// Get implements Store.
func (m *MemStore) Get(key string) (string, bool) {
	v, ok := m.data[key]
	return v, ok
}

// Kind implements Store.
func (m *MemStore) Kind() string { return "memory" }

// ErrFull is returned when a memory store is at capacity.
var ErrFull = errors.New("factoryerr: store is full")

// NullStore accepts everything and remembers nothing.
type NullStore struct{}

// Put implements Store.
func (NullStore) Put(string, string) error { return nil }

// Get implements Store.
func (NullStore) Get(string) (string, bool) { return "", false }

// Kind implements Store.
func (NullStore) Kind() string { return "null" }

// New builds a Store from cfg.
//
// Kinds: "memory" needs Capacity > 0; "null" ignores every other field. An
// unrecognised kind reports an *UnknownKindError naming it, which errors.Is
// matches against ErrUnknownKind. A bad configuration reports an error matching
// ErrBadConfig. New never panics and never returns a non-nil Store with an error.
//
// Examples:
//
//	New(Config{Kind: "memory", Capacity: 8}) => a memory store, nil
//	New(Config{Kind: "memory"})              => nil, error matching ErrBadConfig
//	New(Config{Kind: "sqlite"})              => nil, error matching ErrUnknownKind
func New(cfg Config) (Store, error) {
	// TODO(candidate): validate, then build.
	panic("not implemented")
}

// MustNew is New for start-up paths: it panics when New fails.
func MustNew(cfg Config) Store {
	// TODO(candidate): build or panic.
	panic("not implemented")
}
