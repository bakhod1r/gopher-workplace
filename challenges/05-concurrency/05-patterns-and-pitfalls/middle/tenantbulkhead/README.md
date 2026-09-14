# Per-Tenant Export Bulkhead

**Level:** middle
**Topic:** 05-concurrency → 05-patterns-and-pitfalls

## Context

The reporting service exports files for every tenant on the platform. A single tenant queuing five hundred exports used to occupy the whole worker pool and stall everyone else. The fix is a bulkhead: each tenant gets its own small semaphore, so a tenant can only ever hold a fixed number of slots and the rest of the fleet keeps flowing.

## Task

Implement the stubbed function in [tenantbulkhead.go](tenantbulkhead.go) so that:

1. Run every job concurrently, but never more than `perTenant` jobs of the *same* tenant at once (a value below 1 means 1).
2. Return the receipts in job order.
3. Return `ctx.Err()` with a nil slice when the caller's context is already finished, and `nil, nil` when nothing is queued.
4. On the first export error, cancel the remaining jobs and return that error with a nil slice.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  RunExports(live ctx, [{acme sales} {globex tax}], 2, export)
Output: ["acme/sales" "globex/tax"], nil
```

**Example 2:**

```
Input:  RunExports(live ctx, [{acme ok} {globex bad-1}], 2, export)
Output: nil, errExport
```

**Example 3:**

```
Input:  RunExports(cancelled ctx, [{acme x}], 2, export)
Output: nil, context.Canceled
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Bulkhead | One semaphore per partition key isolates failure and load; a shared pool does not. |
| 2 | Map of channels | `map[string]chan struct{}` built up front on one goroutine is read-only afterwards, so it needs no lock. |
| 3 | Acquire before `go` | Taking the tenant slot in the loop bounds both live exports and live goroutines. |
| 4 | Cancellation with slots held | Cancelled jobs must still release their slot — `defer func(){ <-sem }()` covers every exit. |

## Hint

Build every tenant's semaphore *before* launching anything: writing to the map from the goroutines would be a map race.

## Validate

```bash
make verify
```
