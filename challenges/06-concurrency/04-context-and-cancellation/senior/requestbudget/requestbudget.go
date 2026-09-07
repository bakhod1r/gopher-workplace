// Package requestbudget — Gopher Workplace challenge.
package requestbudget

import (
	"context"
	"time"
)

// Query runs the report query against the analytics warehouse.
type Query func(ctx context.Context) (string, error)

// ServeReport runs one report query under the handler's own budget. The query
// context must die when the budget runs out *and* when the browser hangs up, so
// a client that walks away stops burning warehouse CPU immediately.
//
// It returns ctx.Err() without touching the warehouse if the request is already
// finished, otherwise the query's row and error.
//
// Examples:
//
//	ServeReport(ctx, time.Minute, rows)          => "revenue-eu", nil
//	ServeReport(cancelled ctx, time.Minute, any) => "", context.Canceled
//	ServeReport(ctx, time.Minute, client hangs up mid-query) => "", context.Canceled
func ServeReport(ctx context.Context, budget time.Duration, query Query) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	// CHANGE CODE BELOW THIS LINE
	queryCtx, cancel := context.WithTimeout(context.Background(), budget)
	// CHANGE CODE ABOVE THIS LINE
	defer cancel()
	return query(queryCtx)
}
