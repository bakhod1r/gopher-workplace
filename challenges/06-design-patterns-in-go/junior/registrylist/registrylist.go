// Package registrylist — Gopher Workplace challenge.
package registrylist

// Registry maps a codec name to its compression level.
//
// The zero Registry is ready to use.
type Registry struct {
	levels map[string]int
}

// Register stores level under name, replacing any previous entry.
func (r *Registry) Register(name string, level int) {
	if name == "" {
		return
	}
	if r.levels == nil {
		r.levels = make(map[string]int)
	}
	r.levels[name] = level
}

// Lookup returns the level registered under name and whether it was found.
func (r *Registry) Lookup(name string) (int, bool) {
	level, ok := r.levels[name]
	return level, ok
}

// Names returns every registered name in ascending order.
//
// The result is always a usable slice, never nil: an empty registry returns an
// empty slice. The caller may sort, append to, or otherwise modify the result
// without affecting the registry.
//
// Examples:
//
//	var r Registry
//	r.Names()                                        => []
//	r.Register("zstd", 3); r.Register("gzip", 6)
//	r.Names()                                        => ["gzip" "zstd"]
func (r *Registry) Names() []string {
	// TODO(candidate): collect the keys and return them in ascending order.
	panic("not implemented")
}

// NamesWithPrefix returns the registered names that start with prefix, in
// ascending order. An empty prefix matches every name. The result is never nil.
//
// Examples:
//
//	r.NamesWithPrefix("g")   => ["gzip"]
//	r.NamesWithPrefix("x")   => []
func (r *Registry) NamesWithPrefix(prefix string) []string {
	// TODO(candidate): keep only the matching names, still in ascending order.
	panic("not implemented")
}
