// Package optgroup — Gopher Workplace challenge.
package optgroup

import (
	"errors"
	"time"
)

// Sentinel errors reported by the options.
var (
	ErrEmptyAddr  = errors.New("optgroup: addr is empty")
	ErrBadTimeout = errors.New("optgroup: timeout must be positive")
	ErrBadRetries = errors.New("optgroup: retries must not be negative")
)

// Config is the configured result of New.
type Config struct {
	Addr    string
	Timeout time.Duration
	Retries int
	TLS     bool
}

// Option customises a Config during construction and may reject its input.
type Option func(*Config) error

// WithAddr sets the dial address. An empty addr is rejected with ErrEmptyAddr.
func WithAddr(addr string) Option {
	// TODO(candidate): validate, then set Addr.
	panic("not implemented")
}

// WithTimeout sets the dial timeout. A non-positive d is rejected with ErrBadTimeout.
func WithTimeout(d time.Duration) Option {
	// TODO(candidate): validate, then set Timeout.
	panic("not implemented")
}

// WithRetries sets the retry budget. A negative n is rejected with ErrBadRetries.
func WithRetries(n int) Option {
	// TODO(candidate): validate, then set Retries.
	panic("not implemented")
}

// WithTLS turns TLS on. It never fails.
func WithTLS() Option {
	// TODO(candidate): return an Option that sets TLS.
	panic("not implemented")
}

// Group bundles several options into one, applied atomically: if any member
// fails, Group returns that error and the Config is left exactly as it was —
// no member's write survives. Members run in order, and the whole group behaves
// like a single option to New.
//
// Examples:
//
//	Group(WithRetries(2), WithTLS())        => applies both
//	Group(WithRetries(2), WithTimeout(-1))  => ErrBadTimeout, Retries unchanged
func Group(opts ...Option) Option {
	// TODO(candidate): apply the members to a scratch copy, commit only on success.
	panic("not implemented")
}

// New builds a Config from the defaults, then applies every option in order,
// stopping at the first failure and returning the zero Config with that error.
//
// Defaults: Addr "localhost:0", Timeout 5s, Retries 3, TLS off.
//
// Examples:
//
//	New()                       => Config{"localhost:0", 5s, 3, false}, nil
//	New(WithTLS())              => Config{"localhost:0", 5s, 3, true}, nil
//	New(WithAddr(""))           => Config{}, ErrEmptyAddr
func New(opts ...Option) (Config, error) {
	// TODO(candidate): apply opts in order, stopping at the first error.
	panic("not implemented")
}
