# Batch Buffer

**Level:** staff
**Topic:** 05-concurrency → 01-goroutines
**Mode:** debugging — one planted defect

## Context

The nightly statement run formats millions of lines, so someone did the sensible thing and hoisted the scratch byte buffer out of the loop to stop allocating one per account. Then someone else parallelised the loop. Each change was reviewed on its own and each was reasonable; together they produce statements addressed to the wrong customer.

The code in [batchbuffer.go](batchbuffer.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `RenderStatements` so that:

1. Every line is exactly `"statement:" + account`, in account order.
2. It holds for a 200,000-account batch rendered by 2, 8 and 32 workers — the graded constraint.
3. `go test -race` reports no data race.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
RenderStatements([]string{"a1"}, 1)     => ["statement:a1"]
```

**Example 2:**

```
RenderStatements(nil, 4)                => []
```

**Example 3:**

```
RenderStatements([]string{"a1"}, 0)     => []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Slice headers alias one backing array** | `scratch[:0]` does not copy anything: every worker's `append` writes to the same memory. |
| 2 | **`append` in place vs reallocation** | While the result fits in `cap`, `append` writes into the existing array — which is precisely why the reuse trick is fast, and why it cannot be shared. |
| 3 | **Buffer reuse is per-goroutine** | The optimisation is sound; its scope is one goroutine's stack, not the enclosing function's. |
| 4 | **`string(b)` copies, and too late** | Converting to `string` snapshots the bytes, but another worker may already have overwritten them before the conversion runs. |

## Hint

Two workers evaluate `scratch[:0]`. What address does each of them start writing at?

## Validate

```bash
make verify
go test -race ./...
```
