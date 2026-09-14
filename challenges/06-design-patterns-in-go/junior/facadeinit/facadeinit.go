// Package facadeinit — Gopher Workplace challenge.
package facadeinit

import "errors"

// ErrNotReady is returned by a subsystem whose dependency has not started yet.
var ErrNotReady = errors.New("facadeinit: dependency not started")

// System holds the four subsystems of the service. Each one depends on the
// previous: config, then database, then cache, then api.
type System struct {
	started []string
}

// has reports whether the named subsystem has already started.
func (s *System) has(name string) bool {
	for _, got := range s.started {
		if got == name {
			return true
		}
	}
	return false
}

// StartConfig loads configuration. It depends on nothing.
func (s *System) StartConfig() error {
	s.started = append(s.started, "config")
	return nil
}

// StartDatabase opens the database. It needs the configuration.
func (s *System) StartDatabase() error {
	if !s.has("config") {
		return ErrNotReady
	}
	s.started = append(s.started, "database")
	return nil
}

// StartCache warms the cache. It needs the database.
func (s *System) StartCache() error {
	if !s.has("database") {
		return ErrNotReady
	}
	s.started = append(s.started, "cache")
	return nil
}

// StartAPI serves traffic. It needs the cache.
func (s *System) StartAPI() error {
	if !s.has("cache") {
		return ErrNotReady
	}
	s.started = append(s.started, "api")
	return nil
}

// Started lists the subsystems that have started, in start order.
func (s *System) Started() []string { return s.started }

// Ready reports whether every subsystem — config, database, cache and api — has
// started.
//
// Examples:
//
//	(&System{}).Ready()            => false
//	sys, _ := Boot(); sys.Ready()  => true
func (s *System) Ready() bool {
	// TODO(candidate): report whether all four subsystems are up.
	panic("not implemented")
}

// Boot is the facade over start-up: it creates a System and starts every
// subsystem in dependency order — config, database, cache, api — so no
// subsystem is started before the one it needs.
//
// Boot stops at the first subsystem that fails and returns the partially
// started System together with that error, so the caller can see how far
// start-up got.
//
// Examples:
//
//	sys, err := Boot()
//	sys.Started()  =>  ["config", "database", "cache", "api"]
//	err            =>  nil
func Boot() (*System, error) {
	// TODO(candidate): start the subsystems in dependency order.
	panic("not implemented")
}
