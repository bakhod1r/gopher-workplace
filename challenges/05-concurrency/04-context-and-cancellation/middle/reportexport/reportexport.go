// Package reportexport — Gopher Workplace challenge.
package reportexport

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
func StreamExport(ctx context.Context, rows []string, write WriteRow, finalize Finalize) (int, error) {
	// TODO(candidate): implement this.
	panic("not implemented")
}
