// Package orderpipeline — Gopher Workplace challenge.
package orderpipeline

import "context"

// Stage is one stage of order fulfilment: reserve stock, charge the card,
// book the courier, send the confirmation.
type Stage func(ctx context.Context) error

// RunPipeline runs the fulfilment stages in order under one run context. The
// run context covers the *whole* pipeline: it is what a cancelled order uses to
// stop every stage still to come, so it may only end once the pipeline itself
// is over.
//
// It returns the number of stages completed and the first stage error.
//
// Examples:
//
//	RunPipeline(ctx, 4 stages)                 => 4, nil
//	RunPipeline(ctx, stage 2 fails)            => 1, errCardDeclined
//	RunPipeline(cancelled ctx, 4 stages)       => 0, context.Canceled
func RunPipeline(ctx context.Context, stages []Stage) (int, error) {
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	done := 0
	for _, stage := range stages {
		if err := stage(runCtx); err != nil {
			return done, err
		}
		done++
		// CHANGE CODE BELOW THIS LINE
		cancel()
		// CHANGE CODE ABOVE THIS LINE
	}
	return done, nil
}
