// Package builderdefaults — Gopher Workplace challenge.
package builderdefaults

import "time"

// Server is the built product.
type Server struct {
	Addr     string
	Timeout  time.Duration
	MaxConns int
	Verbose  bool
}

// Defaults every unset field falls back to.
const (
	DefaultAddr     = "localhost:8080"
	DefaultTimeout  = 30 * time.Second
	DefaultMaxConns = 256
	DefaultVerbose  = true
)

// Builder accumulates a Server. The zero Builder is ready to use and builds the
// full set of defaults.
//
// A field the caller never touched falls back to its default. A field the caller
// set keeps that value even when it equals the type's zero value — Timeout(0) and
// Verbose(false) are choices, not omissions.
type Builder struct {
	// TODO(candidate): store the values, and enough to tell "set" from "unset".
}

// NewBuilder returns an empty builder.
func NewBuilder() *Builder {
	// TODO(candidate): return a fresh builder.
	panic("not implemented")
}

// Addr sets the listen address. The last call wins.
func (b *Builder) Addr(addr string) *Builder {
	// TODO(candidate): record the value as set and return b.
	panic("not implemented")
}

// Timeout sets the request timeout. The last call wins.
func (b *Builder) Timeout(d time.Duration) *Builder {
	// TODO(candidate): record the value as set and return b.
	panic("not implemented")
}

// MaxConns sets the connection limit. The last call wins.
func (b *Builder) MaxConns(n int) *Builder {
	// TODO(candidate): record the value as set and return b.
	panic("not implemented")
}

// Verbose sets the logging flag. The last call wins.
func (b *Builder) Verbose(v bool) *Builder {
	// TODO(candidate): record the value as set and return b.
	panic("not implemented")
}

// IsSet reports whether the named field was set on this builder.
//
// Valid names: "addr", "timeout", "maxconns", "verbose". Any other name is false.
func (b *Builder) IsSet(field string) bool {
	// TODO(candidate): report whether that field was recorded.
	panic("not implemented")
}

// Build renders the Server, filling every unset field with its default.
//
// Examples:
//
//	NewBuilder().Build()
//	  => Server{"localhost:8080", 30s, 256, true}
//	NewBuilder().MaxConns(10).Build()
//	  => Server{"localhost:8080", 30s, 10, true}
//	NewBuilder().MaxConns(0).Verbose(false).Build()
//	  => Server{"localhost:8080", 30s, 0, false}
func (b *Builder) Build() Server {
	// TODO(candidate): default the unset fields, keep the set ones as given.
	panic("not implemented")
}
