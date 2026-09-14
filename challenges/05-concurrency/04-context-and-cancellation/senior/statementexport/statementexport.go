// Package statementexport — Gopher Workplace challenge.
package statementexport

import "context"

// Render builds the monthly statement document.
type Render func(ctx context.Context) (string, error)

// GenerateStatement renders a monthly statement, retrying a flaky renderer up
// to attempts times and waiting for a backoff tick between tries. The wait
// between attempts is the longest thing this function does, so it is exactly
// where an abandoned request has to be noticed.
//
// It returns the document on success, ctx.Err() if the request ends between
// attempts, or the final attempt's error.
//
// Examples:
//
//	GenerateStatement(ctx, 3, ticks, renderer that works)      => the document, nil
//	GenerateStatement(ctx, 3, ticks, renderer failing twice)   => the document, nil (3 attempts)
//	GenerateStatement(cancelled ctx, 3, ticks, failing)        => "", context.Canceled (1 attempt)
func GenerateStatement(ctx context.Context, attempts int, backoff <-chan struct{}, render Render) (string, error) {
	var lastErr error

	for i := 0; i < attempts; i++ {
		doc, err := render(ctx)
		if err == nil {
			return doc, nil
		}
		lastErr = err

		// CHANGE CODE BELOW THIS LINE
		<-backoff
		// CHANGE CODE ABOVE THIS LINE
	}
	return "", lastErr
}
