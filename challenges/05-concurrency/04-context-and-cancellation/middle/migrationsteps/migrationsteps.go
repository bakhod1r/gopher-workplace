// Package migrationsteps — Gopher Workplace challenge.
package migrationsteps

import (
	"context"
	"time"
)

// Step is one schema migration together with its inverse.
type Step struct {
	Name string
	// Apply runs the forward migration.
	Apply func(ctx context.Context) error
	// Undo reverses it. It runs on a context detached from the deploy's
	// cancellation, because a rollback that is itself interrupted leaves the
	// schema in a state no version of the code understands.
	Undo func(ctx context.Context) error
}

// ApplySchema runs a migration set as an all-or-nothing deploy. Steps go
// forward in order under the deploy's context; the moment one fails — or the
// deploy is cancelled — every step already applied is undone in reverse order
// under a rollback budget of its own.
//
// It returns the names of the applied steps in order on success, and nil plus
// the reason for the abort otherwise: by the time it returns with an error, the
// schema is back where it started.
//
// Examples:
//
//	ApplySchema(ctx, [add_column, backfill], time.Minute) => ["add_column", "backfill"], nil
//	ApplySchema(ctx, [add_column, bad_step], time.Minute) => nil, the step's error (add_column undone)
//	ApplySchema(cancelled ctx, steps, time.Minute)        => nil, context.Canceled (nothing applied)
func ApplySchema(ctx context.Context, steps []Step, rollbackBudget time.Duration) ([]string, error) {
	// TODO(candidate): implement this.
	panic("not implemented")
}
