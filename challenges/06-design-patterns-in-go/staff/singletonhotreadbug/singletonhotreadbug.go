// Package singletonhotreadbug — Gopher Workplace challenge.
package singletonhotreadbug

import "sync"

// Config is the process-wide configuration. It is replaced wholesale on reload;
// its fields are never mutated in place.
type Config struct {
	Region   string
	MaxConns int
	Version  int
}

// mu serialises reloads against each other. Only writers need it.
var mu sync.Mutex

// CHANGE CODE BELOW THIS LINE

var current = &Config{Region: "eu-west", MaxConns: 100, Version: 1}

// store installs c as the current configuration. Callers hold mu.
func store(c *Config) {
	current = c
}

// Get returns the current configuration.
//
// Get is on every request path and is read from hundreds of goroutines at once,
// while reloads happen a few times a day and can take a while (they read from
// disk). A reload in progress must not stall readers: they keep serving the
// previous configuration until the new one is installed.
//
// The returned pointer is a consistent snapshot — a concurrent reload never
// changes what an already-returned *Config holds.
//
// Examples:
//
//	Get().Region  => "eu-west"
//	Reload(loader); Get().Version => the new version
func Get() *Config {
	mu.Lock()
	defer mu.Unlock()
	return current
}

// CHANGE CODE ABOVE THIS LINE

// Reload builds a new configuration with load and installs it. Reloads are
// serialised against each other, and load may be slow.
func Reload(load func() *Config) {
	mu.Lock()
	defer mu.Unlock()

	c := load()
	store(c)
}
