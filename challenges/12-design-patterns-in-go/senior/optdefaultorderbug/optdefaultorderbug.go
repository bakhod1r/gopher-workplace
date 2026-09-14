// Package optdefaultorderbug — Gopher Workplace challenge.
package optdefaultorderbug

import "time"

// Cache is the configured result of New.
type Cache struct {
	Name    string
	MaxSize int
	TTL     time.Duration
	Evict   bool
}

// Option customises a Cache during construction.
type Option func(*Cache)

// WithName sets the cache name.
func WithName(name string) Option {
	return func(c *Cache) { c.Name = name }
}

// WithMaxSize sets the entry limit. Zero means "unbounded" and is a legal choice.
func WithMaxSize(n int) Option {
	return func(c *Cache) { c.MaxSize = n }
}

// WithTTL sets the entry lifetime. Zero means "never expires" and is a legal choice.
func WithTTL(d time.Duration) Option {
	return func(c *Cache) { c.TTL = d }
}

// WithoutEviction turns background eviction off.
func WithoutEviction() Option {
	return func(c *Cache) { c.Evict = false }
}

// applyDefaults writes the standard configuration into c.
func applyDefaults(c *Cache) {
	c.Name = "cache"
	c.MaxSize = 1024
	c.TTL = time.Minute
	c.Evict = true
}

// New builds a Cache from the defaults, then applies every option in order.
//
// An option always wins over a default, including when it sets a field to its
// zero value: WithMaxSize(0) means "unbounded", not "unset".
//
// Examples:
//
//	New()                    => Cache{"cache", 1024, 1m, true}
//	New(WithMaxSize(10))     => Cache{"cache", 10, 1m, true}
//	New(WithMaxSize(0))      => Cache{"cache", 0, 1m, true}
func New(opts ...Option) Cache {
	var c Cache
	// CHANGE CODE BELOW THIS LINE
	for _, opt := range opts {
		opt(&c)
	}
	applyDefaults(&c)
	// CHANGE CODE ABOVE THIS LINE
	return c
}
