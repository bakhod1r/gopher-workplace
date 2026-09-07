# Whose Tenant Is on This Context?

## Intuition

A context value is found by interface equality on the key, so `"tenant"` and `tenantKey{}` are two entirely different keys that look alike in review. Writing under the string does two bad things at once: this package can no longer find its own value, and everyone else's package suddenly can.

## Approach

1. Keep the unexported `tenantKey struct{}` type as the single identity for this value.
2. Store with `context.WithValue(ctx, tenantKey{}, id)`.
3. Read with the same key and a comma-ok assertion to `string`.
4. Never expose the key, so no other package can read or overwrite the tenant.

## Solution

```go
// Package pricingcache — Gopher Workplace challenge.
package pricingcache

import (
	"context"
	"errors"
)

// ErrNoTenant reports a pricing lookup with no tenant on the context.
var ErrNoTenant = errors.New("no tenant on context")

// tenantKey is the key this package stores the tenant under. It must be
// unforgeable from outside: a cache key built for the wrong tenant hands one
// customer another customer's negotiated price.
type tenantKey struct{}

// WithTenant attaches the tenant id to ctx for everything downstream.
func WithTenant(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, tenantKey{}, id)
}

// Tenant returns the tenant this context belongs to.
func Tenant(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(tenantKey{}).(string)
	return id, ok
}

// PriceCacheKey builds the cache key for one SKU under the context's tenant.
//
// Examples:
//
//	PriceCacheKey(WithTenant(ctx, "acme"), "SKU-1") => "acme/SKU-1", nil
//	PriceCacheKey(ctx, "SKU-1")                     => "", ErrNoTenant
//	Tenant(WithTenant(ctx, "acme"))                 => "acme", true
func PriceCacheKey(ctx context.Context, sku string) (string, error) {
	id, ok := Tenant(ctx)
	if !ok {
		return "", ErrNoTenant
	}
	return id + "/" + sku, nil
}
```

## Walkthrough

- `tenant_on_context` sets `"acme"` and asks for a cache key.
- With the defect the value lands under the string `"tenant"`, while `Tenant` looks under `tenantKey{}` — a miss, so the lookup fails with `ErrNoTenant` even though the tenant is right there.
- `tenant_is_not_written_to_the_shared_namespace` shows the second half: the id is readable by any package that types the same string.
- Writing under `tenantKey{}` fixes both — the round-trip works, and the shared namespace stays empty.

## Pitfalls

- The defect: `WithValue(ctx, "tenant", id)` writes under a plain string key the reader never uses. Fix: `WithValue(ctx, tenantKey{}, id)`.
- Making the key type exported, which re-opens it to collisions and overwrites.
- Passing identity-like data through context values at all when a function parameter would do.
- Skipping the comma-ok assertion, turning a colliding value of another type into a panic.
