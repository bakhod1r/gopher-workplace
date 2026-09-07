// Package dbmigrationwaves — Gopher Workplace challenge.
package dbmigrationwaves

import "context"

// ApplyWaves runs a migration plan wave by wave. Migrations inside one wave
// are independent and run concurrently; wave N+1 may not start until every
// migration in wave N has finished, because later waves depend on the schema
// the earlier ones created.
//
// The applied migration names come back in wave order, sorted within each
// wave. The first failing migration stops the plan: later waves never run and
// the error is returned with a nil slice.
//
// Examples:
//
//	ApplyWaves(live ctx, [["b" "a"] ["c"]], apply) => ["a" "b" "c"]
//	ApplyWaves(live ctx, [["a"] ["bad-c"]], apply) => errMigrate
//	ApplyWaves(cancelled ctx, [["a"]], apply)      => context.Canceled
func ApplyWaves(ctx context.Context, waves [][]string, apply func(context.Context, string) error) ([]string, error) {
	// TODO(candidate): implement this.
	panic("not implemented")
}
