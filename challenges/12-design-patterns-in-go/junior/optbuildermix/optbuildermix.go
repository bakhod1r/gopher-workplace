// Package optbuildermix — Gopher Workplace challenge.
package optbuildermix

// Default values a Server starts from when nothing sets them.
const (
	DefaultPort     = 8080
	DefaultMaxConns = 100
)

// Server is the thing being configured.
type Server struct {
	Host     string
	Port     int
	TLS      bool
	MaxConns int
	Tags     []string
}

// Option is a functional option: a change to apply to a Server. Options travel
// as values — a caller can store one, pass it around, and hand a slice of them
// to a builder without the builder knowing what any of them do.
type Option func(*Server)

// WithPort sets the port.
//
// Examples:
//
//	NewBuilder("db").With(WithPort(5432)).Build().Port  => 5432
func WithPort(port int) Option {
	// TODO(candidate): return an option that sets the port.
	panic("not implemented")
}

// WithTLS turns TLS on.
//
// Examples:
//
//	NewBuilder("db").With(WithTLS()).Build().TLS  => true
func WithTLS() Option {
	// TODO(candidate): return an option that enables TLS.
	panic("not implemented")
}

// WithTag appends a tag. Several WithTag options add several tags, in the order
// they are applied.
//
// Examples:
//
//	NewBuilder("db").With(WithTag("a"), WithTag("b")).Build().Tags  => ["a", "b"]
func WithTag(tag string) Option {
	// TODO(candidate): return an option that appends the tag.
	panic("not implemented")
}

// Builder assembles a Server step by step. Its setters are fluent — each returns
// the builder — so a caller can chain them, and it also collects Options for the
// settings that arrive as values rather than as calls.
//
// The two styles cover different needs: the builder's own setters are the fixed,
// well-known fields, while options are open-ended and can come from configuration
// files, tests, or a caller's own helper.
type Builder struct {
	host     string
	port     int
	maxConns int
	opts     []Option
}

// NewBuilder starts a builder for the given host, with the defaults in place.
//
// Examples:
//
//	NewBuilder("db").Build()  => &Server{Host: "db", Port: 8080, MaxConns: 100}
func NewBuilder(host string) *Builder {
	// TODO(candidate): start a builder holding the host and the defaults.
	panic("not implemented")
}

// Port sets the port and returns the builder, so calls can be chained.
//
// Examples:
//
//	NewBuilder("db").Port(5432).Build().Port  => 5432
func (b *Builder) Port(port int) *Builder {
	// TODO(candidate): record the port and keep the chain going.
	panic("not implemented")
}

// MaxConns sets the connection limit and returns the builder.
//
// Examples:
//
//	NewBuilder("db").MaxConns(10).Build().MaxConns  => 10
func (b *Builder) MaxConns(n int) *Builder {
	// TODO(candidate): record the limit and keep the chain going.
	panic("not implemented")
}

// With collects options to apply at Build time, in the order they are given
// across all With calls. It returns the builder.
//
// Examples:
//
//	NewBuilder("db").With(WithTLS()).With(WithPort(443)).Build()  // both applied
func (b *Builder) With(opts ...Option) *Builder {
	// TODO(candidate): remember the options and keep the chain going.
	panic("not implemented")
}

// Build produces the Server.
//
// The order is what makes the two styles compose: the defaults first, then the
// builder's own setters, then the options — so an option can override a setter,
// and a caller who was handed a builder can still change its mind.
//
// A nil option in the list is skipped rather than called.
//
// Examples:
//
//	NewBuilder("db").Port(5432).With(WithPort(443)).Build().Port  => 443
//	NewBuilder("db").Build().Host                                 => "db"
func (b *Builder) Build() *Server {
	// TODO(candidate): apply the setters, then the options, in that order.
	panic("not implemented")
}
