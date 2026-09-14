// Package failfasttimeout — Gopher Workplace challenge.
package failfasttimeout

import (
	"context"
	"errors"
	"time"
)

var (
	// ErrNoBudget is returned by Run when the pipeline's budget is not positive.
	ErrNoBudget = errors.New("failfasttimeout: budget must be positive")
	// ErrNoSteps is returned by Run when the pipeline has no steps.
	ErrNoSteps = errors.New("failfasttimeout: pipeline has no steps")
)

// Step is one unit of work in the pipeline. Run receives the pipeline's context
// and must honour it: a step that ignores cancellation cannot be interrupted, and
// the budget becomes a suggestion.
type Step struct {
	Name string
	Run  func(ctx context.Context) error
}

// Pipeline runs steps in order under a single time budget.
//
// The budget belongs to the *call*, not to each step. Giving every step its own
// timeout is the usual mistake: five steps with a one-second timeout each is a
// five-second call, and the caller who asked for one second has no way to say so.
type Pipeline struct {
	budget time.Duration
	steps  []Step
}

// New builds a pipeline with the given total budget.
func New(budget time.Duration, steps ...Step) *Pipeline {
	return &Pipeline{budget: budget, steps: steps}
}

// Result reports what a run did.
type Result struct {
	// Completed names the steps that ran to completion, in order.
	Completed []string
	// Failed names the step that returned an error or was cut short, or "" if
	// every step completed.
	Failed string
}

// Run executes every step in order under one deadline derived at entry from the
// pipeline's budget and the caller's context — whichever is tighter wins,
// because a caller's deadline is a ceiling, never something to extend.
//
// It fails fast in three ways:
//   - the budget or the step list is invalid: nothing runs at all;
//   - the context is already done on entry: nothing runs;
//   - the context is done before a step starts: the remaining steps do not run.
//
// A step that returns an error stops the pipeline; that error is returned as-is.
// When the deadline is what stopped the run, the context's error is returned.
//
// Examples:
//
//	New(time.Second, ok("a"), ok("b")).Run(ctx)
//	  => Result{Completed: ["a", "b"]}, nil
//	New(50*time.Millisecond, slow("a"), ok("b")).Run(ctx)
//	  => Result{Failed: "a"}, context.DeadlineExceeded
func (p *Pipeline) Run(ctx context.Context) (Result, error) {
	// TODO(candidate): validate, derive one deadline at entry, then run the
	// steps under it, stopping at the first failure or expiry.
	panic("not implemented")
}

// Remaining reports how much of the budget is left on ctx. A context with no
// deadline has no limit, reported as -1. An expired one reports 0, never a
// negative duration — "how long may I still work" is never less than none.
//
// Examples:
//
//	Remaining(context.Background())  => -1
//	Remaining(expiredCtx)            => 0
func Remaining(ctx context.Context) time.Duration {
	// TODO(candidate): report the time left before the context's deadline.
	panic("not implemented")
}
