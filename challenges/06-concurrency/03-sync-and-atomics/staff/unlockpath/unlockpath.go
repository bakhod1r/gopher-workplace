// Package unlockpath — Gopher Workplace challenge.
package unlockpath

import (
	"errors"
	"sync"
)

// ErrTooLarge is returned for an entry the cache refuses to store.
var ErrTooLarge = errors.New("unlockpath: entry exceeds the per-entry limit")

// Cache is a bounded in-memory cache in front of the object store. Entries
// above the per-entry limit are rejected — a rejection is an ordinary, frequent
// outcome, not an exceptional one, so the reject path is as hot as the store
// path and must leave the cache exactly as usable as it found it.
type Cache struct {
	mu      sync.Mutex
	limit   int
	entries map[string]int
	bytes   int
}

// NewCache returns a cache rejecting entries larger than limit.
func NewCache(limit int) *Cache {
	return &Cache{limit: limit, entries: make(map[string]int)}
}

// Bytes reports the total size of the stored entries.
func (c *Cache) Bytes() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.bytes
}

// Len reports how many entries are stored.
func (c *Cache) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.entries)
}

// Put stores an entry of the given size, reporting ErrTooLarge if it does not
// fit the per-entry limit.
//
// Examples:
//
//	c := NewCache(10); c.Put("a", 4)   => nil, Bytes() == 4
//	c := NewCache(10); c.Put("a", 40)  => ErrTooLarge, cache untouched
func (c *Cache) Put(key string, size int) error {
	// CHANGE CODE BELOW THIS LINE
	c.mu.Lock()

	if size > c.limit {
		return ErrTooLarge
	}

	if old, ok := c.entries[key]; ok {
		c.bytes -= old
	}
	c.entries[key] = size
	c.bytes += size

	c.mu.Unlock()
	return nil
	// CHANGE CODE ABOVE THIS LINE
}
