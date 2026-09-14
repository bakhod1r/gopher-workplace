// Package proxysingleflightbug — Gopher Workplace challenge.
package proxysingleflightbug

import "sync"

// Loader is the expensive subject the proxy stands in front of. It is slow, it
// is rate limited, and it does not enjoy being asked the same question by two
// hundred goroutines at once.
type Loader interface {
	Load(key string) (string, error)
}

// LoaderFunc adapts a function to Loader.
type LoaderFunc func(key string) (string, error)

// Load implements Loader.
func (f LoaderFunc) Load(key string) (string, error) { return f(key) }

// call is one in-flight load. The goroutine that created it performs the load
// and then calls Done; everyone else who wants the same key waits on wg and
// reads val and err afterwards.
type call struct {
	wg  sync.WaitGroup
	val string
	err error
}

// Cache is a caching proxy that collapses duplicate work.
//
// A cache alone is not enough under load: when a hot key expires or is first
// requested, every goroutine that wants it misses at the same instant and they
// all stampede the subject. This proxy admits exactly one loader per key. The
// first arrival becomes the leader and calls the subject; every goroutine that
// arrives while that load is in flight joins it and receives the leader's
// result. The subject sees one call per key, not one per caller.
//
// The subject is never called with the cache lock held: a slow origin must not
// block reads of unrelated keys.
type Cache struct {
	mu       sync.Mutex
	next     Loader
	entries  map[string]string
	inflight map[string]*call
	hits     int
	misses   int
	joined   int
}

// NewCache returns a single-flighting caching proxy in front of next.
func NewCache(next Loader) *Cache {
	return &Cache{
		next:     next,
		entries:  make(map[string]string),
		inflight: make(map[string]*call),
	}
}

// Load returns the value for key. It is safe for concurrent use.
//
// A cached key is answered from memory. An uncached key is loaded from the
// subject exactly once, however many goroutines ask for it at the same moment.
// Failures are shared with the joiners of that call but are never cached.
//
// Examples:
//
//	Load("a")                        => "a-v1", nil   // miss: the subject is called
//	Load("a")                        => "a-v1", nil   // hit
//	200 goroutines Load("cold") at once
//	                                 => the subject is called exactly once
func (c *Cache) Load(key string) (string, error) {
	c.mu.Lock()

	if v, ok := c.entries[key]; ok {
		c.hits++
		c.mu.Unlock()
		return v, nil
	}

	if cl, ok := c.inflight[key]; ok {
		// Someone is already loading this key. Wait for their result instead of
		// asking the subject the same question again.
		c.joined++
		c.mu.Unlock()
		cl.wg.Wait()
		return cl.val, cl.err
	}

	// This goroutine is the leader for key: it performs the load, and every
	// later arrival joins the call it publishes.
	cl := &call{}
	cl.wg.Add(1)
	c.misses++

	// CHANGE CODE BELOW THIS LINE
	c.mu.Unlock()
	// CHANGE CODE ABOVE THIS LINE

	cl.val, cl.err = c.next.Load(key)

	c.mu.Lock()
	if cl.err == nil {
		c.entries[key] = cl.val
	}
	delete(c.inflight, key)
	c.mu.Unlock()

	cl.wg.Done()

	return cl.val, cl.err
}

// Hits reports how many Load calls were answered from the cache.
func (c *Cache) Hits() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.hits
}

// Misses reports how many Load calls became the leader of a load.
func (c *Cache) Misses() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.misses
}

// Joined reports how many Load calls attached themselves to a load that was
// already in flight instead of starting one of their own.
func (c *Cache) Joined() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.joined
}

// Len reports how many entries the cache is holding.
func (c *Cache) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.entries)
}

// Invalidate drops the cached entry for key.
func (c *Cache) Invalidate(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.entries, key)
}
