// Package optserver — Gopher Workplace challenge.
package optserver

// Server is the configured result of New.
type Server struct {
	Host     string
	Port     int
	MaxConns int
	TLS      bool
}

// Option customises a Server during construction.
type Option func(*Server)

// WithHost sets the listen host.
func WithHost(host string) Option {
	// TODO(candidate): return an Option that sets Host.
	panic("not implemented")
}

// WithPort sets the listen port.
func WithPort(port int) Option {
	// TODO(candidate): return an Option that sets Port.
	panic("not implemented")
}

// WithMaxConns sets the connection limit.
func WithMaxConns(n int) Option {
	// TODO(candidate): return an Option that sets MaxConns.
	panic("not implemented")
}

// WithTLS turns TLS on.
func WithTLS() Option {
	// TODO(candidate): return an Option that sets TLS to true.
	panic("not implemented")
}

// New builds a Server from the defaults, then applies every option in the
// order it was passed, so a later option overrides an earlier one.
//
// Defaults: Host "localhost", Port 8080, MaxConns 100, TLS false.
//
// Examples:
//
//	New()                        => &Server{"localhost", 8080, 100, false}
//	New(WithPort(9000))          => &Server{"localhost", 9000, 100, false}
//	New(WithPort(1), WithPort(2)) => &Server{"localhost", 2, 100, false}
func New(opts ...Option) *Server {
	// TODO(candidate): start from the defaults, then apply opts in order.
	panic("not implemented")
}
