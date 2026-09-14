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
	// CHANGE CODE BELOW THIS LINE
	return context.WithValue(ctx, "tenant", id)
	// CHANGE CODE ABOVE THIS LINE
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
