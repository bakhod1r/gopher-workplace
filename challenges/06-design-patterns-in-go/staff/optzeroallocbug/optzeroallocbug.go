// Package optzeroallocbug — Gopher Workplace challenge.
package optzeroallocbug

// Config is the configured result of New.
type Config struct {
	Host     string
	Port     int
	MaxConns int
	TLS      bool
}

// Option customises a Config during construction.
type Option func(*Config)

// WithHost sets the host.
func WithHost(host string) Option {
	return func(c *Config) { c.Host = host }
}

// WithPort sets the port.
func WithPort(port int) Option {
	return func(c *Config) { c.Port = port }
}

// WithMaxConns sets the connection limit.
func WithMaxConns(n int) Option {
	return func(c *Config) { c.MaxConns = n }
}

// WithTLS turns TLS on.
func WithTLS() Option {
	return func(c *Config) { c.TLS = true }
}

// baseline holds the defaults every Config starts from.
var baseline = []Option{
	WithHost("localhost"),
	WithPort(8080),
	WithMaxConns(100),
}

// New builds a Config from the defaults, then applies every option in order.
//
// New sits on a per-request hot path: it is called once per accepted connection,
// so its allocation cost must be flat — at most one allocation, and never one
// that grows with the number of options. The option list is known at the call
// site and nothing about it needs to outlive the call.
//
// Examples:
//
//	New()               => Config{"localhost", 8080, 100, false}
//	New(WithPort(9000)) => Config{"localhost", 9000, 100, false}
//	New(WithTLS())      => Config{"localhost", 8080, 100, true}
func New(opts ...Option) Config {
	var c Config
	// CHANGE CODE BELOW THIS LINE
	all := append(baseline, opts...)
	for _, opt := range all {
		opt(&c)
	}
	// CHANGE CODE ABOVE THIS LINE
	return c
}
