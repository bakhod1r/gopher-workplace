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
		// CHANGE CODE BELOW THIS LINE
		if err := write(ctx, row); err != nil {
			return written, err
		}
		// CHANGE CODE ABOVE THIS LINE
		written++
	}
	return written, nil
}
