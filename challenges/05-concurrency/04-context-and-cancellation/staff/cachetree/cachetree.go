// Package cachetree — Gopher Workplace challenge.
package cachetree

import (
	"context"
	"errors"
	"sync"
)

// ErrMiss reports that a key is not cached.
var ErrMiss = errors.New("cachetree: key not cached")

// tenantKey is the context key carrying the tenant a value belongs to.
type tenantKey struct{}

// WithTenant tags a request context with its tenant.
func WithTenant(ctx context.Context, tenant string) context.Context {
	return context.WithValue(ctx, tenantKey{}, tenant)
}

// Tenant reads the tenant off a context.
func Tenant(ctx context.Context) string {
	v, _ := ctx.Value(tenantKey{}).(string)
	return v
}

// entry is one cached value together with the context its background refresh
// should run under.
type entry struct {
	ctx   context.Context
	value string
}

// Cache holds values that outlive the request that first loaded them, and
// refreshes them in the background long afterwards. The refresh has to keep
// the request's values — the tenant tag decides which shard it reads — without
// keeping the request's cancellation, because that request is over.
type Cache struct {
	mu      sync.Mutex
	entries map[string]entry
}

// NewCache returns an empty cache.
func NewCache() *Cache {
	return &Cache{entries: map[string]entry{}}
}

// Put stores a value loaded during a request.
//
// Examples:
//
//	c.Put(reqCtx, "prices", "v1"); c.Len()  => 1
func (c *Cache) Put(ctx context.Context, key, value string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	// CHANGE CODE BELOW THIS LINE
	c.entries[key] = entry{ctx: ctx, value: value}
	// CHANGE CODE ABOVE THIS LINE
}

// Get returns a cached value.
func (c *Cache) Get(key string) (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entries[key]
	return e.value, ok
}

// Len reports how many entries are cached.
func (c *Cache) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.entries)
}

// Refresh reloads a cached value long after the request that first stored it
// has finished. The loader still sees the request's values; it must not see
// the request's cancellation.
//
// Examples:
//
//	c.Put(reqCtx, "prices", "v1"); cancelReq(); c.Refresh("prices", load)  => "v2", nil
func (c *Cache) Refresh(key string, load func(ctx context.Context) (string, error)) (string, error) {
	c.mu.Lock()
	e, ok := c.entries[key]
	c.mu.Unlock()
	if !ok {
		return "", ErrMiss
	}

	ctx, cancel := context.WithCancel(e.ctx)
	defer cancel()

	value, err := load(ctx)
	if err != nil {
		return "", err
	}

	c.mu.Lock()
	e.value = value
	c.entries[key] = e
	c.mu.Unlock()
	return value, nil
}
