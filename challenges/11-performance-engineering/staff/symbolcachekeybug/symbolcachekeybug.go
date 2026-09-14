// Package symbolcachekeybug — Gopher Workplace challenge.
package symbolcachekeybug

import "sort"

// Symbol is one function in a module's symbol table, at a fixed offset from
// the module's load address.
type Symbol struct {
	Offset uint64
	Name   string
}

// Module is a loaded object: a name, the address it was mapped at, its size,
// and its symbols sorted by offset.
type Module struct {
	Name    string
	Base    uint64
	Size    uint64
	Symbols []Symbol
}

// Resolver turns raw program counters from collected stacks into function
// names. Symbolisation is the expensive half of rendering a profile, so every
// answer is memoised.
type Resolver struct {
	mods   []Module
	cache  map[uint64]string
	hits   int
	misses int
}

// NewResolver builds a resolver over the loaded modules. Each module's symbols
// are sorted by offset.
//
// Examples:
//
//	NewResolver(nil).Resolve(0x1000) => "?"
func NewResolver(mods []Module) *Resolver {
	cp := append([]Module(nil), mods...)
	for i := range cp {
		syms := append([]Symbol(nil), cp[i].Symbols...)
		sort.Slice(syms, func(a, b int) bool { return syms[a].Offset < syms[b].Offset })
		cp[i].Symbols = syms
	}
	return &Resolver{mods: cp, cache: make(map[uint64]string)}
}

// Resolve returns the name of the function containing pc, or "?" if no loaded
// module covers it. Repeated lookups of the same pc are served from the cache.
//
// Examples:
//
//	one module at base 0x400000 with foo at offset 0x10: Resolve(0x400012) => "foo"
//	a pc outside every module: Resolve(0x1) => "?"
func (r *Resolver) Resolve(pc uint64) string {
	m := r.moduleFor(pc)
	if m == nil {
		return "?"
	}
	// CHANGE CODE BELOW THIS LINE
	key := pc - m.Base
	// CHANGE CODE ABOVE THIS LINE
	if name, ok := r.cache[key]; ok {
		r.hits++
		return name
	}
	r.misses++
	name := lookup(m, pc-m.Base)
	r.cache[key] = name
	return name
}

// ResolveStack symbolises a whole stack of program counters, innermost first.
//
// Examples:
//
//	ResolveStack([]uint64{0x400012, 0x500012}) => []string{"foo", "bar"}
func (r *Resolver) ResolveStack(pcs []uint64) []string {
	out := make([]string, len(pcs))
	for i, pc := range pcs {
		out[i] = r.Resolve(pc)
	}
	return out
}

// Stats reports cache hits and misses since the resolver was built.
func (r *Resolver) Stats() (hits, misses int) { return r.hits, r.misses }

// CacheLen reports how many distinct keys the cache holds.
func (r *Resolver) CacheLen() int { return len(r.cache) }

func (r *Resolver) moduleFor(pc uint64) *Module {
	for i := range r.mods {
		m := &r.mods[i]
		if pc >= m.Base && pc < m.Base+m.Size {
			return m
		}
	}
	return nil
}

// lookup finds the symbol covering off within a module, by taking the last
// symbol whose offset is at or below off.
func lookup(m *Module, off uint64) string {
	i := sort.Search(len(m.Symbols), func(i int) bool { return m.Symbols[i].Offset > off })
	if i == 0 {
		return "?"
	}
	return m.Symbols[i-1].Name
}
