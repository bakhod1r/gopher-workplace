// Package singletonconfig — Gopher Workplace challenge.
package singletonconfig

import "sync"

// Config is the process-wide configuration.
type Config struct {
	Env      string
	MaxConns int
}

// loads counts how many times the loader ran. Tests read it; production would not
// have it.
var loads int

// Loads reports how many times the configuration has been built.
func Loads() int { return loads }

// load builds the configuration. It is deliberately expensive-looking: it must run
// exactly once for the life of the process.
func load() *Config {
	loads++
	return &Config{Env: "production", MaxConns: 100}
}

var (
	once     sync.Once
	instance *Config
)

// Get returns the process-wide configuration, building it on first use.
//
// Every call returns the same pointer, and the loader runs exactly once no matter
// how many goroutines call Get at the same time.
//
// Examples:
//
//	a, b := Get(), Get()
//	a == b        // true
//	Loads()       // 1
func Get() *Config {
	// TODO(candidate): build once, then always return the same instance.
	panic("not implemented")
}

// Env returns the configured environment, initialising the configuration if needed.
func Env() string {
	// TODO(candidate): read through the singleton.
	panic("not implemented")
}
