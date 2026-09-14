// Package schemaregistry — Gopher Workplace challenge.
package schemaregistry

import (
	"sync"
	"sync/atomic"
)

// Schema is a compiled Avro schema. Compiling one is expensive and hits the
// registry service, so exactly one compilation per registry is allowed.
type Schema struct {
	Subject string
	Version int
}

// Registry lazily compiles the schema on first use. The fast path must stay
// lock-free: every decode consults the registry.
type Registry struct {
	mu     sync.Mutex
	schema atomic.Pointer[Schema]
}

// Schema returns the compiled schema, compiling it with load on first use.
// load is called at most once for the lifetime of the Registry, however many
// goroutines arrive at the same moment.
//
// Examples:
//
//	first call            => load() result, load called once
//	every later call      => the same *Schema, load not called again
//	100 concurrent calls  => one load, one shared *Schema
func (r *Registry) Schema(load func() *Schema) *Schema {
	if s := r.schema.Load(); s != nil {
		return s
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	// CHANGE CODE BELOW THIS LINE
	s := load()
	// CHANGE CODE ABOVE THIS LINE

	r.schema.Store(s)
	return s
}
