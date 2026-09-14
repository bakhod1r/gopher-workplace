// Package resultpublish — Gopher Workplace challenge.
package resultpublish

import "context"

// Fetch runs work on its own goroutine and returns whichever happens first:
// the result, or the caller's cancellation. Callers cancel constantly — a
// browser tab closing cancels the request — so the work goroutine must be able
// to finish and exit even when nobody is left to receive its result.
//
// Examples:
//
//	Fetch(ctx, func() string { return "quote" })  => "quote", nil
//	Fetch(cancelledCtx, work)                     => "", context.Canceled
func Fetch(ctx context.Context, work func() string) (string, error) {
	// CHANGE CODE BELOW THIS LINE
	out := make(chan string)
	// CHANGE CODE ABOVE THIS LINE

	go func() {
		out <- work()
	}()

	select {
	case v := <-out:
		return v, nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}
