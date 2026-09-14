// Package valuekey — Gopher Workplace challenge.
package valuekey

import "context"

// Tenant identifies the customer a request belongs to. Every query, every log
// line and every quota check reads it back out of the context, so reading
// somebody else's value here is a cross-tenant data leak, not a bug report.
//
// The request context is decorated by middleware from several packages —
// tracing, auth, the framework itself — none of which know about each other or
// about this package.

// CHANGE CODE BELOW THIS LINE
// tenantKey identifies this package's value inside a context.
const tenantKey = "tenant"

// CHANGE CODE ABOVE THIS LINE

// WithTenant returns a context carrying the tenant id.
//
// Examples:
//
//	ctx = WithTenant(ctx, "acme"); Tenant(ctx)  => "acme", true
func WithTenant(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, tenantKey, id)
}

// Tenant reports the tenant id carried by ctx, if any.
//
// Examples:
//
//	Tenant(context.Background())  => "", false
func Tenant(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(tenantKey).(string)
	return id, ok
}
