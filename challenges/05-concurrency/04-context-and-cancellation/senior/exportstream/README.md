# Stopping an Export the Client Abandoned

**Level:** senior
**Topic:** 05-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

The CSV export endpoint streams a few hundred thousand rows straight from a database cursor to the client. People start an export, get bored, and close the tab — and the service keeps paging the entire result set to a socket nobody is reading. The loop is supposed to notice.

The code in [exportstream.go](exportstream.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `StreamExport` so that:

1. Before writing each row, the loop checks whether the download is still wanted and returns `ctx.Err()` if it is not.
2. The count returned is the number of rows actually written.
3. A writer error stops the export and is returned as-is.
4. An already-cancelled or already-expired download writes nothing at all.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  StreamExport(ctx, 5 rows, ok writer)
Output: 5, nil
```

**Example 2:**

```
Input:  StreamExport(cancelled ctx, 5 rows, ok writer)
Output: 0, context.Canceled
```

_Explanation:_ not one row is written.

**Example 3:**

```
Input:  StreamExport(ctx, 5 rows, client leaves while row-2 is written)
Output: 3, context.Canceled
```

_Explanation:_ rows 0-2 are already out; row-3 is never attempted.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Polling `ctx.Done()`** | A `select` with a `default` is the non-blocking way to ask "is this still wanted?" inside a loop. |
| 2 | **Cooperative cancellation** | Nothing stops a running loop for you; cancellation is a signal your code has to read. |
| 3 | **Partial results** | A cancelled stream reports how far it got, not zero and not an assumed total. |

## Hint

The writer never looks at the context. Which leaves exactly one place in this function that could.

## Validate

```bash
make verify
go test -race ./...
```
