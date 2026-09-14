// Package configloader — Gopher Workplace challenge.
package configloader

import "sync"

// Config is the service configuration snapshot.
type Config struct {
	Region   string
	Replicas int
}

// Loader fetches the configuration from the control plane exactly once and
// serves the same snapshot to every caller afterwards. Handlers call Load on
// the request path, so the fetch must happen once and only once.
type Loader struct {
	once     sync.Once
	cfg      Config
	source   func() Config
	fetches  int
	fallback Config
}

// NewLoader returns a loader that pulls from source on first use, and falls
// back to the compiled-in defaults only when no source is configured.
func NewLoader(source func() Config) *Loader {
	return &Loader{
		source:   source,
		fallback: Config{Region: "unset", Replicas: 1},
	}
}

// loadDefaults installs the compiled-in fallback configuration.
func (l *Loader) loadDefaults() {
	l.cfg = l.fallback
}

// loadFromSource pulls the live configuration from the control plane.
func (l *Loader) loadFromSource() {
	if l.source == nil {
		l.cfg = l.fallback
		return
	}
	l.fetches++
	l.cfg = l.source()
}

// Load returns the configuration, fetching it from the control plane on the
// first call and reusing that snapshot forever after.
//
// Examples:
//
//	NewLoader(src).Load()  => Config{Region: "eu-west", Replicas: 3}
func (l *Loader) Load() Config {
	// CHANGE CODE BELOW THIS LINE
	l.once.Do(l.loadDefaults)
	// CHANGE CODE ABOVE THIS LINE
	return l.cfg
}

// Fetches reports how many times the control plane was actually called.
func (l *Loader) Fetches() int { return l.fetches }
