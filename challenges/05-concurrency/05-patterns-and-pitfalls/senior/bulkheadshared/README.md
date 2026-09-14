# Tenant Export Bulkhead

**Level:** senior
**Topic:** 05-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

The reporting service runs exports for every tenant on the platform under two limits: a global cap that protects the box, and a per-tenant bulkhead so that one tenant queuing five hundred exports cannot occupy every slot and starve everybody else.

The code in [bulkheadshared.go](bulkheadshared.go) compiles, builds a semaphore for every tenant, and still lets one tenant take the whole machine. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `RunExports` so that:

1. No more than `perTenant` jobs of the *same* tenant run at once.
2. The global cap still applies across all tenants.
3. Receipts come back in job order, and every slot taken is released.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
RunExports([{acme a} {globex b}], 4, 2, export) => ["acme/a" "globex/b"]
```

**Example 2:**

```
RunExports([{acme a}], 4, 2, export) => ["acme/a"]
```

**Example 3:**

```
RunExports(nil, 4, 2, export) => []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Bulkhead** | Isolation needs a semaphore *per partition key*; a shared one is a pool, not a bulkhead. |
| 2 | **Two limits, two channels** | The global cap and the per-tenant cap are independent and are acquired in a fixed order. |
| 3 | **Dead code that looks alive** | The per-tenant semaphores are built and never used — the map assignment keeps the compiler quiet. |
| 4 | **Same-key load** | A mixed-tenant test hides this completely; the probe has to hammer one tenant. |

## Hint

Every tenant has a semaphore. Which one does a job actually take?

## Validate

```bash
make verify
go test -race ./...
```
