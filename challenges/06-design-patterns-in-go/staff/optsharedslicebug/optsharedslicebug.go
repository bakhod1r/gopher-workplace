// Package optsharedslicebug — Gopher Workplace challenge.
package optsharedslicebug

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

// base holds the default options. It is deliberately over-allocated: an earlier
// commit added spare capacity "so appending the caller's options doesn't have to
// grow the slice".
var base = func() []Option {
	s := make([]Option, 0, 8)
	return append(s, WithHost("localhost"), WithPort(8080), WithMaxConns(100))
}()

// New builds a Config from the default options, then applies every option in
// order, so a later option overrides an earlier one.
//
// New is called concurrently from every connection handler. Concurrent calls
// must be fully independent: no call may observe or disturb another's options,
// and the package's defaults must survive every call unchanged.
//
// Examples:
//
//	New()               => Config{"localhost", 8080, 100, false}
//	New(WithPort(9000)) => Config{"localhost", 9000, 100, false}
//	New(WithTLS())      => Config{"localhost", 8080, 100, true}
func New(opts ...Option) Config {
	var c Config
	// CHANGE CODE BELOW THIS LINE
	all := append(base, opts...)
	for _, opt := range all {
		opt(&c)
	}
	// CHANGE CODE ABOVE THIS LINE
	return c
}
