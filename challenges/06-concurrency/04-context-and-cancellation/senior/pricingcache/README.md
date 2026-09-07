# Whose Tenant Is on This Context?

**Level:** senior
**Topic:** 06-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

Every pricing lookup is namespaced by the tenant carried on the request context, so one customer can never be served another's negotiated price. Since a release, `PriceCacheKey` reports `ErrNoTenant` for requests that plainly set a tenant — and the tenant id is showing up in an unrelated middleware's logs.

The code in [pricingcache.go](pricingcache.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `WithTenant` so that:

1. `WithTenant` stores the tenant under this package's own key type.
2. `Tenant` finds what `WithTenant` stored, and nothing else.
3. A tenant set on the context must not be readable under a plain string key by any other package.
4. `PriceCacheKey` returns `tenant/sku` or `ErrNoTenant`.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  PriceCacheKey(WithTenant(ctx, "acme"), "SKU-1")
Output: "acme/SKU-1", nil
```

**Example 2:**

```
Input:  PriceCacheKey(ctx, "SKU-1")
Output: "", ErrNoTenant
```

_Explanation:_ no tenant on the context at all.

**Example 3:**

```
Input:  PriceCacheKey(ctx carrying another package's "tenant" value, "SKU-1")
Output: "", ErrNoTenant
```

_Explanation:_ a foreign value is not our tenant.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Context key identity** | `Value` matches on the key's dynamic type *and* value, so the type is half the identity. |
| 2 | **Writer and reader must agree** | A mismatched pair silently reads nothing — no compile error, no panic. |
| 3 | **The shared value namespace** | Writing under a plain string publishes your data to every package on the path. |

## Hint

Look at the key `WithTenant` writes and the key `Tenant` reads. Are they the same key?

## Validate

```bash
make verify
go test -race ./...
```
