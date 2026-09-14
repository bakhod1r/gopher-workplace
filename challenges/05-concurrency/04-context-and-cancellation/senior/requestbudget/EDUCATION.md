# A Report Query Bound to the Request

## Intuition

A context is a tree, and cancellation only travels from parent to child. Deriving from `context.Background()` plants a new root: the deadline still works, but the branch is no longer attached to the request, so a client hang-up can never reach it.

## Approach

1. Return `ctx.Err()` early when the request is already finished.
2. Derive the query context from `ctx`, not from a fresh root: `context.WithTimeout(ctx, budget)`.
3. `defer cancel()` so the timer is released on every return path.
4. Hand `queryCtx` to the query and return its results untouched.

## Solution

```go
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
	queryCtx, cancel := context.WithTimeout(ctx, budget)
	defer cancel()
	return query(queryCtx)
}
```

## Walkthrough

- `client_hangs_up_mid_query` starts a live request and the query cancels it from the inside, then waits on its own `ctx.Done()`.
- With the defect, `queryCtx` descends from `context.Background()`; cancelling the request changes nothing and the wait runs out, returning `errNoPropagation`.
- Derived from `ctx`, the cancel reaches `queryCtx` immediately and the query returns `context.Canceled`.
- The other cases pass either way — which is exactly why the bug survived review.

## Pitfalls

- The defect: `context.WithTimeout(context.Background(), budget)` detaches the query from the request. Fix: derive from `ctx`.
- `context.TODO()` in the same position has the same effect — it is a placeholder, not a parent.
- Detaching on purpose is a real technique (`context.WithoutCancel`), but only for work that must outlive the request.
- Forgetting `defer cancel()` leaks the timer until the deadline fires.
