// Package proxycache — Gopher Workplace challenge.
package proxycache

// Loader is the expensive subject the proxy stands in front of. It reports an
// error when the key cannot be loaded.
type Loader interface {
	Load(key string) (string, error)
}

// LoaderFunc adapts a function to Loader.
type LoaderFunc func(key string) (string, error)

// Load implements Loader.
func (f LoaderFunc) Load(key string) (string, error) { return f(key) }

// Cache is a caching proxy in front of a Loader. It satisfies Loader itself, so
// it can be dropped in wherever the subject was used.
type Cache struct {
	// TODO(candidate): add the fields the proxy needs.
}

// NewCache returns a caching proxy in front of next.
//
// Example:
//
//	c := NewCache(LoaderFunc(func(k string) (string, error) { return "v:" + k, nil }))
//	c.Load("a")   => "v:a", nil
func NewCache(next Loader) *Cache {
	// TODO(candidate): store next and prepare the cache.
	panic("not implemented")
}

// Load returns the value for key, consulting the subject only on a miss.
//
// The first call for a key is a miss: it reaches the subject, and a successful
// result is remembered. Every later call for that key is a hit, answered from
// memory without touching the subject.
//
// A failed load is not remembered: the error is returned to the caller and the
// next call for that key reaches the subject again.
//
// Examples:
//
//	c.Load("a")   => "v:a", nil    // miss, subject called
//	c.Load("a")   => "v:a", nil    // hit, subject not called
//	c.Load("bad") => "", err       // miss, error returned, nothing cached
func (c *Cache) Load(key string) (string, error) {
	// TODO(candidate): look the key up, fall back to the subject on a miss.
	panic("not implemented")
}

// Hits reports how many Load calls were answered from the cache.
//
// Example:
//
//	c.Load("a"); c.Load("a"); c.Hits()   => 1
func (c *Cache) Hits() int {
	// TODO(candidate): report the hit count.
	panic("not implemented")
}

// Misses reports how many Load calls had to consult the subject, whether or not
// the subject succeeded.
//
// Example:
//
//	c.Load("a"); c.Load("a"); c.Misses()   => 1
func (c *Cache) Misses() int {
	// TODO(candidate): report the miss count.
	panic("not implemented")
}

// Invalidate drops the cached entry for key, so the next Load is a miss again.
// Invalidating a key that is not cached does nothing.
//
// Example:
//
//	c.Load("a"); c.Invalidate("a"); c.Load("a")   // the subject is called twice
func (c *Cache) Invalidate(key string) {
	// TODO(candidate): remove the entry.
	panic("not implemented")
}
