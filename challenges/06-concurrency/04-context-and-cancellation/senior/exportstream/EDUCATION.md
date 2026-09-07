# Stopping an Export the Client Abandoned

## Intuition

Cancellation in Go is cooperative: `cancel()` closes a channel and that is all it does. A loop that never reads that channel — and hands the context to a writer that ignores it too — will happily run to completion long after everyone stopped caring.

## Approach

1. At the top of each iteration, `select` on `ctx.Done()` with a `default` branch so the check never blocks.
2. On `Done`, return the rows written so far together with `ctx.Err()`.
3. Otherwise write the row, returning the writer's error unchanged if it fails.
4. Increment the counter only after a successful write.

## Solution

```go
// Package exportstream — Gopher Workplace challenge.
package exportstream

import "context"

// WriteRow streams one CSV row to the client connection.
type WriteRow func(ctx context.Context, row string) error

// StreamExport writes the rows of a CSV export to the client one at a time.
// The export is long — hundreds of thousands of rows — so the loop must notice
// the download being cancelled between rows and stop instead of paging the rest
// of the result set out of the database for nobody.
//
// It returns the number of rows written and the reason it stopped: nil for a
// complete export, ctx.Err() for a cancelled download, or the writer's error.
//
// Examples:
//
//	StreamExport(ctx, 5 rows, ok writer)            => 5, nil
//	StreamExport(cancelled ctx, 5 rows, ok writer)  => 0, context.Canceled
//	StreamExport(ctx, 5 rows, client leaves at row 2) => 3, context.Canceled
func StreamExport(ctx context.Context, rows []string, write WriteRow) (int, error) {
	written := 0
	for _, row := range rows {
		select {
		case <-ctx.Done():
			return written, ctx.Err()
		default:
		}
		if err := write(ctx, row); err != nil {
			return written, err
		}
		written++
	}
	return written, nil
}
```

## Walkthrough

- `client_leaves_mid_export` writes row-0 and row-1 normally.
- Writing row-2 cancels the download from inside the writer, but that write still succeeds, so `written` reaches 3.
- The fourth iteration's `select` sees `Done` closed and returns `3, context.Canceled` — the writer is called exactly three times.
- With the defect there is no check: all five rows are written and the export reports `5, nil`.

## Pitfalls

- The defect: the loop body writes without ever consulting `ctx.Done()`. Fix: a non-blocking `select` on `ctx.Done()` before each write.
- Using `select` without `default` — that blocks the loop until cancellation, which is the opposite of what is wanted.
- Checking only once before the loop: fine for a fast call, useless for a long stream.
- Returning `0` on cancellation and throwing away the count of rows already on the wire.
