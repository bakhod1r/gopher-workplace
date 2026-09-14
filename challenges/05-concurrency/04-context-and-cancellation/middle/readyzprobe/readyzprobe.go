// Package readyzprobe — Gopher Workplace challenge.
package readyzprobe

import (
	"context"
	"time"
)

// Check verifies one dependency of this service.
type Check struct {
	Name  string
	Probe func(ctx context.Context) error
}

// Result is one dependency's verdict, reported in the order the checks were
// configured so the /readyz body is stable between scrapes.
type Result struct {
	Name string
	Err  error
}

// RunReadinessProbe answers /readyz by checking every dependency at once. Unlike
// a fan-out that aborts on the first failure, a readiness probe must run all of
// them: an operator staring at a failing pod needs the whole picture, not the
// name of whichever dependency happened to fail first.
//
// Each check gets its own sub-deadline carved from the probe budget, so one
// hanging dependency cannot keep the kubelet waiting on the whole endpoint. The
// probe returns the per-check results in configuration order plus true when
// every dependency is healthy; a finished caller context returns nil results
// and ctx.Err().
//
// Examples:
//
//	RunReadinessProbe(ctx, [db, cache], time.Second) => [{db nil} {cache nil}], true, nil
//	RunReadinessProbe(ctx, [db, cache broken], 1s)   => [{db nil} {cache err}], false, nil
//	RunReadinessProbe(cancelled ctx, checks, 1s)     => nil, false, context.Canceled
func RunReadinessProbe(ctx context.Context, checks []Check, perCheck time.Duration) ([]Result, bool, error) {
	// TODO(candidate): implement this.
	panic("not implemented")
}
