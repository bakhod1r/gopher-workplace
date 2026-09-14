# Stop Exporting When the Download Is Abandoned

## Intuition

There is no channel to select on inside a row loop — there is just a lot of work. The cancellation check has to be something you *do*, once per unit of work, and `ctx.Err()` is a cheap atomic load designed for exactly that rhythm. Per row is the right granularity: often enough that an abandoned download dies immediately, rare enough that the check costs nothing next to a write.

The second half is the bookkeeping. An export that stops early has still written rows, and the caller needs both numbers — how much went out, and why it stopped. Naming the results and finalising in a `defer` makes those two facts impossible to get out of sync, no matter which of the four exits the function takes.

## Approach

1. Declare named results `(rowsWritten int, err error)`.
2. `defer func() { finalize(rowsWritten, err) }()` as the first statement.
3. For each row: `if err = ctx.Err(); err != nil { return rowsWritten, err }`.
4. `if err = write(ctx, row); err != nil { return rowsWritten, err }`.
5. Increment `rowsWritten` only after a successful write; return `(rowsWritten, nil)` at the end.

## Solution

```go
import (
	"context"
)

// WriteRow streams one CSV row to the client's download connection.
type WriteRow func(ctx context.Context, row string) error

// Finalize closes the export: it flushes the writer and, when the export was
// abandoned, marks the download as incomplete so nobody treats a truncated file
// as a full report. It is always called exactly once.
type Finalize func(rowsWritten int, err error)

// StreamExport writes an accounting report row by row to a client that may
// disappear at any moment. Before every row it re-reads the request context, so
// a customer who closes the download stops the query walk on the very next row
// instead of after the last of two million.
//
// It returns the number of rows actually written together with the reason the
// export stopped: nil when the whole report went out, ctx.Err() when the client
// went away, or the writer's own error. Whatever happens, finalize is called
// once with the same pair.
//
// Examples:
//
//	StreamExport(ctx, ["a", "b"], write, finalize)        => 2, nil
//	StreamExport(ctx, rows, writer that hangs up, finalize) => 2, context.Canceled
//	StreamExport(cancelled ctx, rows, write, finalize)    => 0, context.Canceled
func StreamExport(ctx context.Context, rows []string, write WriteRow, finalize Finalize) (rowsWritten int, err error) {
	defer func() { finalize(rowsWritten, err) }()

	for _, row := range rows {
		if err = ctx.Err(); err != nil {
			return rowsWritten, err
		}
		if err = write(ctx, row); err != nil {
			return rowsWritten, err
		}
		rowsWritten++
	}
	return rowsWritten, nil
}
```

## Walkthrough

- **Whole report.** Four checks, four writes, four increments, `(4, nil)`, and `finalize(4, nil)` closes the file cleanly.
- **Client closes after row 2.** The writer cancels on its second call, which still succeeds — the bytes were already handed to the socket — so the count reaches 2. The *third* iteration's guard sees `context.Canceled` and returns `(2, context.Canceled)`. `write` was called exactly twice: the check happens before the work, not after.
- **Broken pipe on row 3.** `write` returns `errBrokenPipe` before the increment, so the count stays at 2 while the error explains the stop. The failing row is not claimed as written.
- **Already-gone client.** The very first guard fires: zero writes, `(0, context.Canceled)`, and `finalize` still runs, because the deferred call was registered before the loop.
- **Empty report.** Zero iterations, `(0, nil)`, one finalise. The `defer` is what makes this case free.

## Pitfalls

- Incrementing before the write succeeds — the count then includes a row the client never received.
- Checking `ctx.Err()` after the write instead of before: you burn one extra row of work on every cancellation, and on an empty context check the loop can run to completion.
- Calling `finalize` at each `return` site by hand: four call sites, and the one you forget is always the error path.
- Using a plain `defer finalize(rowsWritten, err)` without the closure — the arguments are evaluated *when the defer statement runs*, so it would always report `(0, nil)`.
- Selecting on `<-ctx.Done()` per row when there is nothing to block on: `ctx.Err()` is the non-blocking form, and it does not allocate.
