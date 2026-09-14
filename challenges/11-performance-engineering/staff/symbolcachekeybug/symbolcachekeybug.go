// Package symbolcachekeybug — Gopher Workplace challenge.
package symbolcachekeybug

// Symbol is one resolved frame: a function name, the module it was loaded
// from, and its offset inside that module. Two modules routinely export the
// same name, so a symbol is identified by module and name together.
type Symbol struct {
	Module string
	Name   string
	Offset uint64
}

type cacheKey struct {
	module string
	name   string
}

// Cache interns symbols: every distinct symbol gets one stable id, and
// resolving the same symbol again must return that id without growing the
// cache.
type Cache struct {
	ids  map[cacheKey]int
	syms []Symbol
}

// NewCache returns an empty Cache.
func NewCache() *Cache {
	return &Cache{ids: make(map[cacheKey]int)}
}

// keyFor builds the cache key that identifies a symbol.
//
// Examples:
//
//	keyFor(Symbol{"libc.so", "malloc", 0x20}) => a key distinct from
//	keyFor(Symbol{"app", "malloc", 0x40})
func keyFor(s Symbol) cacheKey {
	// CHANGE CODE BELOW THIS LINE
	return cacheKey{name: s.Name}
	// CHANGE CODE ABOVE THIS LINE
}

// Resolve returns the id for s, interning it on first sight.
func (c *Cache) Resolve(s Symbol) int {
	k := keyFor(s)
	if id, ok := c.ids[k]; ok {
		return id
	}
	id := len(c.syms)
	c.syms = append(c.syms, s)
	c.ids[k] = id
	return id
}

// Symbol returns the symbol interned under id.
func (c *Cache) Symbol(id int) Symbol { return c.syms[id] }

// Len reports how many distinct symbols the cache holds.
func (c *Cache) Len() int { return len(c.syms) }
