// Package proxynegativecachebug — Gopher Workplace challenge.
package proxynegativecachebug

// Loader is the subject the proxy stands in front of. It fails while the origin
// is unreachable and succeeds again once it recovers.
type Loader interface {
	Load(key string) (string, error)
}

// LoaderFunc adapts a function to Loader.
type LoaderFunc func(key string) (string, error)

// Load implements Loader.
func (f LoaderFunc) Load(key string) (string, error) { return f(key) }

type entry struct {
	val string
}

// Cache is a caching proxy in front of a Loader.
//
// It remembers what the subject *answered*. It must never remember that the
// subject *failed*: an error describes the origin right now, not the value of
// the key, so a failed load leaves the cache exactly as it was and the next call
// for that key consults the subject again.
type Cache struct {
	next    Loader
	entries map[string]*entry
	hits    int
	misses  int
}

// NewCache returns a caching proxy in front of next.
func NewCache(next Loader) *Cache {
	return &Cache{next: next, entries: make(map[string]*entry)}
}

// Load returns the value for key, consulting the subject only on a miss.
//
// Examples:
//
//	Load("a")            => "a-v1", nil   // miss: subject called, value cached
//	Load("a")            => "a-v1", nil   // hit: subject not called
//	Load("x") while down => "", err       // miss: error returned, nothing cached
//	Load("x") once up    => "x-v1", nil   // miss again: the failure was not sticky
func (c *Cache) Load(key string) (string, error) {
	if e, ok := c.entries[key]; ok {
		c.hits++
		return e.val, nil
	}

	c.misses++
	v, err := c.next.Load(key)

	// CHANGE CODE BELOW THIS LINE
	c.entries[key] = &entry{val: v}
	if err != nil {
		return "", err
	}
	// CHANGE CODE ABOVE THIS LINE

	return v, nil
}

// Hits reports how many Load calls were answered from the cache.
func (c *Cache) Hits() int { return c.hits }

// Misses reports how many Load calls had to consult the subject.
func (c *Cache) Misses() int { return c.misses }

// Len reports how many entries the cache is holding.
func (c *Cache) Len() int { return len(c.entries) }

// Invalidate drops the cached entry for key.
func (c *Cache) Invalidate(key string) { delete(c.entries, key) }
