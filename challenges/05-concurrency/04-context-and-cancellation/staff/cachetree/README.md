# Cache Tree

**Level:** staff
**Topic:** 06-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

Values loaded during a request are cached and refreshed in the background long after that request has finished. The refresh still needs the request's *values* — the tenant tag decides which shard it reads — but it must not inherit the request's *cancellation*, because that request ended minutes ago.

The code in [cachetree.go](cachetree.go) compiles, caches and serves correctly, and every background refresh fails with `context.Canceled` in production. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Put` so that:

1. A refresh works after the request that populated the entry has been cancelled.
2. The refresh context still carries the request's values (`Tenant` must survive).
3. A cache miss returns `ErrMiss`; a loader error is propagated and leaves the old value in place.
4. After 100_000 requests cache an entry each and finish, every entry stays refreshable and the goroutine count stays bounded.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
c.Put(reqCtx, "prices", "v1"); cancelReq(); c.Refresh("prices", load)   => "reloaded", nil
```

**Example 2:**

```
refresh context: Tenant(ctx)   => "acme"
```

**Example 3:**

```
c.Refresh("nothing", load)     => "", ErrMiss
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`context.WithoutCancel`** | Keeps the values, drops the deadline and the cancellation — exactly the split this cache needs. |
| 2 | **Request scope vs cache scope** | A request context is a lifetime, and storing one in a longer-lived object imports that lifetime. |
| 3 | **Retention as a leak** | Every cached entry pins the request's whole context chain and its cancellation registration. |
| 4 | **Values are not cancellation** | The two travel together in one type, which is what makes this easy to get wrong. |

## Hint

`context.Background()` would fix the cancellation half and silently break the tenant half. Both halves are asserted.

## Validate

```bash
make verify
go test -race ./...
```
