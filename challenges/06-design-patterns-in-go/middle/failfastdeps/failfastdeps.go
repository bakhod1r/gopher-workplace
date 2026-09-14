// Package failfastdeps — Gopher Workplace challenge.
package failfastdeps

import (
	"errors"
	"time"
)

// Logger records service lifecycle lines.
type Logger interface {
	Log(line string)
}

// Store reads configuration values.
type Store interface {
	Get(key string) (string, bool)
}

// Deps is everything a Service needs from the outside world. Every field is
// required.
type Deps struct {
	Logger Logger
	Store  Store
	Clock  func() time.Time
}

// ErrMissingDependency matches every failure Start reports for an absent
// dependency.
var ErrMissingDependency = errors.New("missing dependency")

// MissingDepError names one dependency that was not supplied. It wraps
// ErrMissingDependency.
type MissingDepError struct {
	Name string
}

// Error implements error.
func (e *MissingDepError) Error() string {
	// TODO(candidate): return `missing dependency: <name>`.
	panic("not implemented")
}

// Unwrap makes errors.Is(err, ErrMissingDependency) true.
func (e *MissingDepError) Unwrap() error {
	// TODO(candidate): report ErrMissingDependency.
	panic("not implemented")
}

// Service is a started service.
type Service struct {
	deps    Deps
	started time.Time
}

// Started reports when the service was started, as read from its clock.
func (s *Service) Started() time.Time { return s.started }

// Name returns the service name read from the store at start-up, or "unnamed"
// when the store has no "name" key.
func (s *Service) Name() string {
	if v, ok := s.deps.Store.Get("name"); ok {
		return v
	}
	return "unnamed"
}

// Start wires a Service from d.
//
// Every dependency is checked before any of them is used: if one or more are
// missing, Start touches nothing, returns a nil *Service, and reports one error
// joining a *MissingDepError per absent dependency, in field order
// ("Logger", "Store", "Clock"). Each joined error satisfies
// errors.Is(err, ErrMissingDependency).
//
// With every dependency present, Start reads the clock once to stamp the start
// time, then logs exactly one line, "started", and returns the service.
//
// Examples:
//
//	Start(Deps{})                          => nil, err naming Logger, Store and Clock
//	Start(Deps{Logger: l})                 => nil, err naming Store and Clock; l is never called
//	Start(Deps{Logger: l, Store: s, Clock: c}) => &Service{…}, nil
func Start(d Deps) (*Service, error) {
	// TODO(candidate): collect the missing dependencies first; only then wire up.
	panic("not implemented")
}
