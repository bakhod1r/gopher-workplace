// Package deadlinesplit — Gopher Workplace challenge.
package deadlinesplit

import (
	"context"
	"errors"
	"time"
)

// ErrNoBudget reports that the remaining time cannot cover the reserve plus at
// least one usable step.
var ErrNoBudget = errors.New("deadlinesplit: no budget left")

// StepBudget splits the time that is left across the steps of a pipeline.
// reserve is held back once, for the whole pipeline, to pay for writing the
// response after the last step. The result is the per-step budget and is
// always strictly positive; when the arithmetic cannot produce one,
// ErrNoBudget is returned instead of a budget that is already spent.
//
// Examples:
//
//	StepBudget(time.Second, 4, 100*time.Millisecond)   => 225ms, nil
//	StepBudget(100*time.Millisecond, 4, 50*time.Millisecond) => 12.5ms, nil
//	StepBudget(40*time.Millisecond, 4, 50*time.Millisecond)  => 0, ErrNoBudget
func StepBudget(remaining time.Duration, steps int, reserve time.Duration) (time.Duration, error) {
	if steps <= 0 {
		return 0, ErrNoBudget
	}
	// CHANGE CODE BELOW THIS LINE
	per := remaining/time.Duration(steps) - reserve
	// CHANGE CODE ABOVE THIS LINE
	if per <= 0 {
		return 0, ErrNoBudget
	}
	return per, nil
}

// StepContext derives the context for one pipeline step from parent, giving it
// the per-step share of whatever budget is left. A parent with no deadline
// yields a child with no deadline.
//
// Examples:
//
//	StepContext(ctxWithHourDeadline, 4, time.Second)  => live child, nil
//	StepContext(ctxAlreadyExpired, 4, time.Second)    => nil, ErrNoBudget
func StepContext(parent context.Context, steps int, reserve time.Duration) (context.Context, context.CancelFunc, error) {
	deadline, ok := parent.Deadline()
	if !ok {
		ctx, cancel := context.WithCancel(parent)
		return ctx, cancel, nil
	}
	per, err := StepBudget(time.Until(deadline), steps, reserve)
	if err != nil {
		return nil, nil, err
	}
	ctx, cancel := context.WithTimeout(parent, per)
	return ctx, cancel, nil
}
