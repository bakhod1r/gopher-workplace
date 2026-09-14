// Package tenantscope — Gopher Workplace challenge.
package tenantscope

import (
	"context"
	"errors"
	"time"
)

// contextKey keeps this package's context keys unforgeable by other packages.
type contextKey string

const (
	// TenantKey addresses the tenant slug scoped onto a request context.
	TenantKey contextKey = "tenant"
	// RequestIDKey addresses the request id set by the edge proxy.
	RequestIDKey contextKey = "request-id"
)

// ErrNoTenant reports an inbound call whose metadata carried no tenant.
var ErrNoTenant = errors.New("request metadata has no tenant")

// Handler is the RPC implementation at the end of the interceptor chain.
type Handler func(ctx context.Context) (string, error)

// ScopeRequest is the server-side interceptor every inbound RPC passes
// through. It lifts the tenant out of the call metadata onto the context so
// that every layer below — repositories, cache keys, audit log — reads the same
// tenant instead of passing it as an argument through nine call sites. It also
// caps the call with the server's per-request budget.
//
// Values already on the context, such as the edge proxy's request id, survive:
// scoping adds, it never replaces.
//
// It returns ErrNoTenant when the metadata carries no usable tenant, ctx.Err()
// when the call is already over — including when the budget leaves no time at
// all — and otherwise whatever the handler returns.
//
// Examples:
//
//	ScopeRequest(ctx, {"tenant": "acme"}, handler, time.Second) => the handler's reply
//	ScopeRequest(ctx, {}, handler, time.Second)                 => "", ErrNoTenant
//	ScopeRequest(cancelled ctx, {"tenant": "acme"}, h, 1s)      => "", context.Canceled
func ScopeRequest(ctx context.Context, metadata map[string]string, handle Handler, budget time.Duration) (string, error) {
	// TODO(candidate): implement this.
	panic("not implemented")
}
