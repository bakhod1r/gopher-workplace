# Scope the Tenant onto the Call Context

## Intuition

`context.WithValue` is the narrowest tool in the package and the most abused. The rule of thumb that keeps it honest: it is for data that describes the *call* rather than the *work* — tenant, request id, locale, auth subject. Those cross every layer, are read by code that has no business taking them as parameters, and are meaningless outside the request. A repository's SQL string is not that; a tenant is.

The second idea is that contexts are a linked list built by wrapping. `WithValue` returns a new context pointing at the old one, and `Value` walks up the chain, so adding the tenant cannot possibly remove the request id — unless you accidentally derive from `context.Background()` instead of the parent.

## Approach

1. `if err := ctx.Err(); err != nil { return "", err }`.
2. `tenant := metadata["tenant"]` (indexing a nil map is fine and yields `""`); empty means `ErrNoTenant`.
3. `callCtx, cancel := context.WithTimeout(context.WithValue(ctx, TenantKey, tenant), budget)`; `defer cancel()`.
4. `if err := callCtx.Err(); err != nil { return "", err }`.
5. `return handle(callCtx)`.

## Solution

```go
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
	if err := ctx.Err(); err != nil {
		return "", err
	}

	tenant := metadata["tenant"]
	if tenant == "" {
		return "", ErrNoTenant
	}

	callCtx, cancel := context.WithTimeout(context.WithValue(ctx, TenantKey, tenant), budget)
	defer cancel()

	if err := callCtx.Err(); err != nil {
		return "", err
	}

	return handle(callCtx)
}
```

## Walkthrough

- **Scoped call.** The handler reads `"acme"` from `TenantKey` *and* `"req-7"` from `RequestIDKey`, because `WithValue` wrapped the parent instead of starting from scratch. It also sees a deadline: the budget rides along on the same context.
- **No tenant.** Missing key, empty value, and a nil map all collapse to the same `""` — indexing a nil map is legal in Go and returns the zero value, so one check covers three test cases.
- **Zero budget.** `WithTimeout(parent, 0)` returns a context that is already done, which is why the second guard exists. The first guard ran before that context existed and could not have known.
- **Dead caller.** The first guard returns `context.Canceled` (or `DeadlineExceeded` for an expired inbound deadline) with no handler call and no allocation of a scoped context.
- The handler's own error travels back untouched: an interceptor translates transport concerns, not business ones.

## Pitfalls

- `context.WithValue(ctx, "tenant", tenant)` with an untyped string key: another package doing the same thing overwrites yours, and `go vet` flags it.
- Building the scoped context from `context.Background()` "to keep it clean" — you drop the deadline, the cancellation, and the request id all at once.
- Skipping the post-derivation guard: with a zero or negative budget the handler runs against a context that is already dead, does a round trip to the database, and throws the result away.
- Putting optional *parameters* in the context because it saves typing. Values are invisible to the compiler; a missing one is a runtime nil, not a build error.
- Returning `ErrNoTenant` wrapped in a transport error so callers can no longer `errors.Is` it.
