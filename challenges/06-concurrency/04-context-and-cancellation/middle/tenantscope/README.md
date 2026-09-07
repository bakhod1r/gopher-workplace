# Scope the Tenant onto the Call Context

**Level:** middle
**Topic:** 06-concurrency → 04-context-and-cancellation

## Context

Every inbound RPC on a multi-tenant service arrives with a tenant in its metadata. Threading that string as an argument through nine layers is how tenants leak into each other's data: one forgotten parameter and a cache key is written without it. The server interceptor instead scopes the tenant onto the context once, alongside the per-request budget, and everything below reads it from there. Two rules make this safe: the key type must be unexported so no other package can collide with it, and scoping must *add* to the context, never rebuild it — the edge proxy's request id has to survive.

## Task

Implement the exported function(s) in [tenantscope.go](tenantscope.go) so that:

1. Return `("", ctx.Err())` immediately if the inbound call context is already finished.
2. Read `metadata["tenant"]`; a missing or empty value returns `("", ErrNoTenant)` without calling the handler.
3. Derive the call context with `context.WithValue(ctx, TenantKey, tenant)`, then cap it with `context.WithTimeout(..., budget)` and `defer cancel()`.
4. Re-check the derived context: a budget that leaves no time returns `("", ctx.Err())` and the handler is never called.
5. Otherwise return `handle(callCtx)` unchanged.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  ScopeRequest(live ctx, {"tenant": "acme"}, handler, time.Hour)
Output: "reply for acme", nil   (handler also still sees request id "req-7")
```

**Example 2:**

```
Input:  ScopeRequest(live ctx, {"locale": "en"}, handler, time.Hour)
Output: "", ErrNoTenant   (handler never runs)
```

**Example 3:**

```
Input:  ScopeRequest(live ctx, {"tenant": "acme"}, handler, 0)
Output: "", context.DeadlineExceeded   (handler never runs)
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`context.WithValue` and key types** | An unexported named type as the key makes collisions between packages impossible; a bare `string` key does not. |
| 2 | **Contexts are layered, not replaced** | Each derivation wraps the parent, so earlier values stay reachable through the new context. |
| 3 | **Checking after deriving** | A zero or negative budget produces an already-expired context; the guard before deriving would not have caught it. |

## Hint

Two guards, not one: `ctx.Err()` before you derive, and `callCtx.Err()` after.

## Validate

```bash
make verify
```
