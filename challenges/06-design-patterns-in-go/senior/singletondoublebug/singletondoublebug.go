// Package singletondoublebug — Gopher Workplace challenge.
package singletondoublebug

import "sync"

// Cache is the process-wide cache.
type Cache struct {
	ID   int
	data map[string]string
	mu   sync.RWMutex
}

// Put stores a value.
func (c *Cache) Put(k, v string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[k] = v
}

// Get reads a value.
func (c *Cache) Get(k string) (string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	v, ok := c.data[k]
	return v, ok
}

var (
	mu       sync.Mutex
	instance *Cache
	built    int
)

// Builds reports how many caches have been built.
func Builds() int {
	mu.Lock()
	defer mu.Unlock()
	return built
}

// newCache builds a cache. Callers must hold mu.
func newCache() *Cache {
	built++
	return &Cache{ID: built, data: make(map[string]string)}
}

// Get returns the process-wide cache, building it on first use.
//
// Exactly one cache is ever built, however many goroutines call Get at once, and
// every caller receives that same cache.
//
// Examples:
//
//	Get() == Get()  // true
//	Builds()        // 1
func Get() *Cache {
	// CHANGE CODE BELOW THIS LINE
	if instance != nil {
		return instance
	}

	mu.Lock()
	defer mu.Unlock()
	instance = newCache()
	return instance
	// CHANGE CODE ABOVE THIS LINE
}

// Reset drops the instance. It exists for tests.
func Reset() {
	mu.Lock()
	defer mu.Unlock()
	instance = nil
	built = 0
}
