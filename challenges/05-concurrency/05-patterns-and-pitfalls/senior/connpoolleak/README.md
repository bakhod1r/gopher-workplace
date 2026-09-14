# Database Connection Pool

**Level:** senior
**Topic:** 06-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

The query runner borrows a connection from a fixed pool, runs a query, and gives the connection back. The pool is a buffered channel of connection IDs — receive to borrow, send to return. Queries fail routinely: a syntax error from a report builder, a permission denied, a statement timeout.

The code in [connpoolleak.go](connpoolleak.go) compiles and works perfectly until queries start failing, at which point the service stops serving entirely. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `RunQueries` so that:

1. Every borrowed connection is returned to the pool, on the failure path as well as the success path.
2. Rows come back in query order; a failed query leaves its slot empty and increments the failure count.
3. The runner still works when there are far more failures than connections.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
RunQueries(["a" "b"], 2, exec) => ["rows:a" "rows:b"], 0
```

**Example 2:**

```
RunQueries(["a" "bad-b" "c"], 2, exec) => ["rows:a" "" "rows:c"], 1
```

**Example 3:**

```
RunQueries(nil, 2, exec) => [], 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Resource release on every path** | Borrow-and-return has exactly one correct shape: `defer` the return immediately after the borrow. |
| 2 | **Pool starvation** | Every leaked connection permanently shrinks the pool; after `size` failures nothing can run. |
| 3 | **Failure-only bugs** | The happy path exercises the return; only the error path skips it. |
| 4 | **Hang, not crash** | A starved pool produces no error at all — just requests that never complete. |

## Hint

Trace one failing query. What does it do with the connection it took?

## Validate

```bash
make verify
go test -race ./...
```
