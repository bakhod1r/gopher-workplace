// Package sessionrevoke — Gopher Workplace challenge.
package sessionrevoke

import (
	"context"
)

// Query runs one statement on a checked-out database session.
type Query func(ctx context.Context) (string, error)

// KillSession asks the database to terminate the backend process still running
// the statement. It is called at most once, from the context's own goroutine.
type KillSession func()

// RunGuardedQuery runs a statement on behalf of an HTTP client and makes sure
// the database stops working the instant the client goes away. A killer is
// armed with context.AfterFunc before the statement starts; if the request ends
// first the killer fires and the rows are thrown away, because a revoked
// session cannot be trusted to have produced a complete answer.
//
// The armed killer is always disarmed before returning, so a request that
// finishes normally never terminates a session that is already back in the
// pool.
//
// Examples:
//
//	RunGuardedQuery(ctx, statement returning "42 rows", kill) => "42 rows", nil
//	RunGuardedQuery(cancelled ctx, statement, kill)           => "", context.Canceled  (kill not armed)
//	RunGuardedQuery(ctx, statement whose client hangs up, kill) => "", context.Canceled  (kill fired)
func RunGuardedQuery(ctx context.Context, query Query, kill KillSession) (string, error) {
	// TODO(candidate): implement this.
	panic("not implemented")
}
