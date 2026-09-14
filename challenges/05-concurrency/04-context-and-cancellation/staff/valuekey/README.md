# Value Key

**Level:** staff
**Topic:** 05-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

The tenant id travels with the request context. Every query, every log line and every quota check reads it back out, which makes reading the wrong one a cross-tenant data leak rather than a bug report.

The context is decorated along the way by middleware from tracing, auth and the framework — packages written by people who have never heard of this one, and who pick their own names for their own values.

The code in [valuekey.go](valuekey.go) compiles and round-trips the tenant correctly on its own. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect so that:

1. `WithTenant` / `Tenant` still round-trip the id.
2. A context with no tenant reports `("", false)`.
3. Unrelated middleware storing its own value cannot overwrite or shadow the tenant, whatever name it chose.
4. An unrelated value of another type is never read as a tenant id.
5. Do not change the exported signatures or the tests.

Change only the code between the markers. Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
ctx = WithTenant(ctx, "acme"); Tenant(ctx)              => "acme", true
```

**Example 2:**

```
Tenant(context.Background())                             => "", false
```

**Example 3:**

```
WithTenant(ctx,"acme") then other middleware adds its own value  => still "acme"
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Context keys are compared by value *and* type** | `"tenant"` from any package is the same key; `ctxKey{}` from yours is not. |
| 2 | **Unexported key types** | An unexported type cannot be constructed elsewhere, which makes the key unforgeable. |
| 3 | **Shadowing is silent** | The newest value for a key wins; nothing warns you that it was somebody else's. |
| 4 | **Type-asserting with `, ok`** | Even with a private key, assert rather than panic on an unexpected type. |

## Hint

Two packages both store something under the name `"tenant"`. What does `ctx.Value` compare to decide whether those are the same key?

## Validate

```bash
make verify
go test -race ./...
```
