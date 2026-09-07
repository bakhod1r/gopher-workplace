# Stop Exporting When the Download Is Abandoned

**Level:** middle
**Topic:** 06-concurrency → 04-context-and-cancellation

## Context

The accounting export streams a two-million-row CSV straight to the client's connection. Customers routinely start one, get bored, and close the tab. Without a context check in the row loop the server keeps paging the ledger and writing into a socket nobody is reading — the single most common way a reporting endpoint takes a database down. The loop must therefore ask "is the client still there?" once per row, and whatever the answer, the export has to be finalised exactly once so a truncated file is never mistaken for a complete one.

## Task

Implement the exported function(s) in [reportexport.go](reportexport.go) so that:

1. It walks `rows` in order, checking `ctx.Err()` at the top of each iteration and stopping with that error if the request is finished.
2. It counts only rows that `write` accepted.
3. It stops at the first `write` error and reports it — the failing row is not counted.
4. It calls `finalize` exactly once, on every exit path, with the same `(rowsWritten, err)` pair it returns.
5. An empty report writes nothing and returns `(0, nil)` — but still finalises.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  StreamExport(live ctx, 4 rows, writer that accepts everything, finalize)
Output: 4, nil   (finalize(4, nil))
```

**Example 2:**

```
Input:  StreamExport(live ctx, 4 rows, writer whose client closes after row 2, finalize)
Output: 2, context.Canceled   (write called twice, finalize(2, context.Canceled))
```

**Example 3:**

```
Input:  StreamExport(cancelled ctx, 4 rows, writer, finalize)
Output: 0, context.Canceled   (write never called, finalize(0, context.Canceled))
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Polling `ctx.Err()` in a loop** | For CPU- or IO-bound loops with no channel to select on, a cheap per-iteration `ctx.Err()` is the cancellation check. |
| 2 | **Cleanup on cancellation** | `defer` with named return values lets one line finalise correctly for success, failure, and cancellation alike. |
| 3 | **Partial progress is a result** | Cancellation does not mean "nothing happened"; the count written so far is part of the answer. |

## Hint

Name the return values `(rowsWritten int, err error)` and let `defer func() { finalize(rowsWritten, err) }()` handle every exit.

## Validate

```bash
make verify
```
